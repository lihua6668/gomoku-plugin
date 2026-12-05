package main

import (
 "context"
 "errors"
 "os"
 "path/filepath"
 "strconv"
 "strings"
 "time"

 "go.etcd.io/bbolt"
)

const (
 gomokuAccessOn = "开启崇仁坊"
 gomokuAccessOff = "关闭崇仁坊"
 gomokuAccessFile = "gomoku_group_access.db"
)

var (
 gomokuAccessMeta = []byte("meta")
 gomokuAccessCutoff = []byte("migration_at")
 gomokuAccessGroups = []byte("groups")
 gomokuAccessLate = []byte("post_migration_join")
 gomokuAccessEpoch = []byte("table_epoch")
 gomokuAccessUnavailable = errors.New("group access database unavailable")
)

type gomokuGroupAccess struct {
 db *bbolt.DB
 cutoff time.Time
 groups map[gomokuKey]gomokuGroupGate // guarded by engine mutex; keys omit game
}

type gomokuGroupGate struct {
 ctx context.Context // non-nil only for an open group; also controls all queued group pushes
 cancel context.CancelFunc
 retryAt time.Time // only set when Bee's joined time was unavailable
}

func gomokuAccessKey(k gomokuKey) gomokuKey { return gomokuKey{robot:k.robot, group:k.group} }

func gomokuOpenAccess(dir string, now time.Time) (*gomokuGroupAccess, error) {
 if dir == "" {return nil,gomokuAccessUnavailable}
 if err:=os.MkdirAll(dir,0700); err!=nil {return nil,err}
 db,err:=bbolt.Open(filepath.Join(dir,gomokuAccessFile),0600,&bbolt.Options{Timeout:400*time.Millisecond})
 if err!=nil {return nil,err}
 s:=&gomokuGroupAccess{db:db, cutoff:now.UTC(), groups:make(map[gomokuKey]gomokuGroupGate)}
 err=db.Update(func(tx *bbolt.Tx) error {
  b,err:=tx.CreateBucketIfNotExists(gomokuAccessMeta)
  if err!=nil{return err}
  if raw:=b.Get(gomokuAccessCutoff); raw!=nil {
   s.cutoff,err=time.Parse(time.RFC3339Nano,string(raw))
   if err!=nil{return err}
   if s.cutoff.IsZero(){return gomokuAccessUnavailable}
   return nil
  }
  return b.Put(gomokuAccessCutoff,[]byte(s.cutoff.Format(time.RFC3339Nano)))
 })
 if err!=nil {_=db.Close();return nil,err}
 return s,nil
}

// Return the end of the timestamp's precision window. For example, a date
// without a time cannot prove an old membership on the migration day itself.
func gomokuJoinTimeEnd(raw string) (time.Time,bool) {
 raw=strings.TrimSpace(raw)
 if len(raw)>64 {return time.Time{},false}
 if sec,err:=strconv.ParseInt(raw,10,64); err==nil && sec>0 {
  switch len(raw) {
  case 10: return time.Unix(sec,0).Add(time.Second),true
  case 13: return time.UnixMilli(sec).Add(time.Millisecond),true
  }
 }
 if t,err:=time.Parse(time.RFC3339Nano,raw);err==nil && t.Year()>=2000 {return t.Add(time.Second),true}
 raw=strings.NewReplacer("/","-","年","-","月","-","日","").Replace(raw)
 for _,f:=range []struct{layout string; precision time.Duration}{
  {"2006-1-2 15:04:05",time.Second}, {"2006-1-2 15:04",time.Minute}, {"2006-1-2T15:04:05",time.Second}, {"2006-1-2",24*time.Hour},
 } {
  // Bee timestamps without a timezone use Beijing time.
  if t,err:=time.ParseInLocation(f.layout,raw,gomokuBeijing);err==nil && t.Year()>=2000 {return t.Add(f.precision),true}
 }
 return time.Time{},false
}

func (s *gomokuGroupAccess) stored(k gomokuKey) (on, known bool, err error) {
 err=s.db.View(func(tx *bbolt.Tx) error {
  r:=tx.Bucket([]byte(k.robot));if r==nil{return nil}
  if b:=r.Bucket(gomokuAccessGroups); b!=nil {
   switch string(b.Get([]byte(k.group))) {
   case "on": on,known=true,true;return nil
   case "off": known=true;return nil
   case "":
   default:return gomokuAccessUnavailable
   }
  }
  if b:=r.Bucket(gomokuAccessLate);b!=nil && b.Get([]byte(k.group))!=nil {known=true}
  return nil
 })
 return
}

func(s *gomokuGroupAccess) save(k gomokuKey, bucket []byte, value string) error {
 return s.db.Update(func(tx *bbolt.Tx)error {
  r,err:=tx.CreateBucketIfNotExists([]byte(k.robot));if err!=nil{return err}
  b,err:=r.CreateBucketIfNotExists(bucket);if err!=nil{return err}
  if err:=b.Put([]byte(k.group),[]byte(value));err!=nil{return err}
  if string(bucket)==string(gomokuAccessLate)||value=="off" {
   epochs,err:=r.CreateBucketIfNotExists(gomokuAccessEpoch);if err!=nil{return err}
   return epochs.Put([]byte(k.group),[]byte(gomokuNewLobbyID()))
  }
  return nil
 })
}

func(s *gomokuGroupAccess) tableEpoch(k gomokuKey)(epoch string,err error){
 if s==nil{return "",gomokuAccessUnavailable}
 err=s.db.View(func(tx *bbolt.Tx)error{
  if r:=tx.Bucket([]byte(k.robot));r!=nil{
   if b:=r.Bucket(gomokuAccessEpoch);b!=nil{epoch=string(b.Get([]byte(k.group)))}
  }
  return nil
 })
 return
}

func(s *gomokuGroupAccess) setMemory(k gomokuKey,on bool,retryAt time.Time){
 g:=s.groups[k]
 if on {
  if g.ctx!=nil{return}
  g.ctx,g.cancel=context.WithCancel(context.Background())
 } else {
  if g.cancel!=nil{g.cancel()}
  g=gomokuGroupGate{retryAt:retryAt}
 }
 s.groups[k]=g
}

// A fresh Bee callback can resolve an automatic default; never call Bee under
// the engine mutex or keep its context in an async job.
func(e *gomokuEngine) groupOpen(bee *BeeAPI,k gomokuKey) bool {
 k=gomokuAccessKey(k)
 e.mu.Lock()
 s:=e.access
 if s==nil {e.mu.Unlock();return false}
 now:=time.Now()
 if g,ok:=s.groups[k];ok && (g.retryAt.IsZero()||now.Before(g.retryAt)){e.mu.Unlock();return g.ctx!=nil}
 on,known,err:=s.stored(k)
 if err!=nil {e.audit.record("group_access_read_failed");e.mu.Unlock();return false}
 if known {s.setMemory(k,on,time.Time{});e.mu.Unlock();return on}
 cutoff:=s.cutoff
 retryAt:=now.Add(time.Minute)
 // Cache the pending/unknown result so other callbacks do not flood Bee.
 s.setMemory(k,false,retryAt)
 e.mu.Unlock()
 status,err:=bee.GetRobotGroupStatus(k.group)
 end,ok:=gomokuJoinTimeEnd(status.JoinedAt)
 known=err==nil && ok && (status.RobotID=="" || status.RobotID==k.robot)
 on=known && !end.After(cutoff)
 e.mu.Lock()
 defer e.mu.Unlock()
 if e.access!=s{return false}
 if g:=s.groups[k];g.retryAt!=retryAt{return g.ctx!=nil}
 if known{s.setMemory(k,on,time.Time{})}
 return on
}

// Caller holds the engine mutex; no Bee call is ever made from a push worker.
func(e *gomokuEngine) groupPushContext(k gomokuKey) context.Context {
 if e.access==nil{return nil}
 return e.access.groups[gomokuAccessKey(k)].ctx
}

func(e *gomokuEngine) setGroupAccess(k gomokuKey,sender string,on bool) (string,bool) {
 k=gomokuAccessKey(k)
 e.mu.Lock()
 defer e.mu.Unlock()
 if !planeIsOwner(sender){return "",false}
 s:=e.access
 if s==nil{return "群开关数据不可用，请检查插件数据目录。",true}
 value:="off";if on{value="on"}
 if err:=s.save(k,gomokuAccessGroups,value);err!=nil {
  e.audit.record("group_access_write_failed")
  return "群开关保存失败，本群状态未改动。",true
 }
 s.setMemory(k,on,time.Time{})
 if on{return "本群已开启崇仁坊。",true}
 e.clearGroupAccessTables(k)
 return "本群已关闭崇仁坊。现有棋桌已清理，不判胜负、不结算；历史统计保留。",true
}

// The robot's own membership events invalidate cached defaults and pending
// pushes. They never overwrite the owner's explicit on/off setting.
func(e *gomokuEngine) groupMembershipChanged(k gomokuKey){
 k=gomokuAccessKey(k)
 e.mu.Lock()
 defer e.mu.Unlock()
 if s:=e.access;s!=nil {
  s.setMemory(k,false,time.Time{})
  if err:=s.save(k,gomokuAccessLate,"1");err!=nil {e.audit.record("group_access_membership_write_failed")}
  if on,known,err:=s.stored(k);err==nil && known && on {delete(s.groups,k)}
 }
 e.clearGroupAccessTables(k)
}

func(e *gomokuEngine) clearGroupAccessTables(k gomokuKey){
 // The access transaction first invalidates old snapshots, even if the
 // separate live database cannot be cleaned right now.
 e.purgeSavedTables(k,false)
 e.clearTablesLocked(k.robot,k.group,false)
 delete(e.activeSaves,k)
 if e.push!=nil {delete(e.push.checks,k)}
}
