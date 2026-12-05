package main

import (
 "bytes"
 "encoding/gob"
 "reflect"
 "time"

 "go.etcd.io/bbolt"
)

// Separate versioned root in gomoku_daily.db. Never prune with Beijing dates.
var gomokuLiveBucket=[]byte("_live_tables")
var gomokuLiveClock=[]byte("\x00clock") // reserved root value, not a robot bucket
const gomokuLiveVersion=1
const gomokuLiveCheckpoint=5*time.Second
const gomokuSaveErrorText="棋桌保存失败，本次操作未生效。请检查插件数据目录后重试。"

type savedGroup struct {
 Version int
 Epoch string
 Tables []savedTable
 Specs map[chessKind]savedSpec
}

func (e *gomokuEngine) savedGroup(k gomokuKey) (v savedGroup) {
 v.Version=gomokuLiveVersion
 for _,game:=range chessKinds{
  k.game=game
  if r:=e.rooms[k];r!=nil && r.table!=nil{v.Tables=append(v.Tables,saveTable(r.table))}
  if p,ok:=e.specRequests[k];ok{
   if v.Specs==nil{v.Specs=make(map[chessKind]savedSpec)}
   v.Specs[game]=savedSpec{p.host,p.lobbyID,p.expires,p.mineMode}
  }
 }
 return
}

func (v savedGroup) empty() bool {return len(v.Tables)==0&&len(v.Specs)==0}
func gomokuEncodeLive(v savedGroup)([]byte,error){
 if v.empty(){return nil,nil}
 var buf bytes.Buffer
 err:=gob.NewEncoder(&buf).Encode(v)
 return buf.Bytes(),err
}

func gomokuPutLive(tx *bbolt.Tx,k gomokuKey,data []byte)error{
 root:=tx.Bucket(gomokuLiveBucket)
 if data==nil{
  if root==nil{return nil};robot:=root.Bucket([]byte(k.robot));if robot==nil{return nil}
  if err:=robot.Delete([]byte(k.group));err!=nil{return err}
  if id,_:=robot.Cursor().First();id==nil{return root.DeleteBucket([]byte(k.robot))}
  return nil
 }
 var err error
 if root==nil{root,err=tx.CreateBucketIfNotExists(gomokuLiveBucket);if err!=nil{return err}}
 robot,err:=root.CreateBucketIfNotExists([]byte(k.robot));if err!=nil{return err}
 return robot.Put([]byte(k.group),data)
}

func gomokuPutCheckpoint(tx *bbolt.Tx,now time.Time)error{
 root:=tx.Bucket(gomokuLiveBucket);if root==nil{return nil}
 raw,err:=now.UTC().MarshalBinary();if err!=nil{return err}
 return root.Put(gomokuLiveClock,raw)
}

// Clamp an already-due timer to a short grace period rather than expiring a
// table at load time. Never shift startedAt, which is a real-world timestamp.
func gomokuResumeAt(t,stop,now time.Time) time.Time{
 if t.IsZero(){return t}
 remaining:=t.Sub(stop)
 if remaining<=0 {remaining=2*time.Second}
 return now.Add(remaining)
}

func (t *gomokuTable) resumeClock(stop,now time.Time){
 t.deadline=gomokuResumeAt(t.deadline,stop,now);t.idleAt=gomokuResumeAt(t.idleAt,stop,now)
 t.flightAutoAt=gomokuResumeAt(t.flightAutoAt,stop,now);t.flightPushAt=gomokuResumeAt(t.flightPushAt,stop,now)
 t.marketAutoAt=gomokuResumeAt(t.marketAutoAt,stop,now);t.marketPushAt=gomokuResumeAt(t.marketPushAt,stop,now)
 if t.market.trade.buyer!=0 {
  if !stop.Before(t.market.trade.until) {t.market.trade=marketTrade{};t.market.last="地块报价已到期，未成交。"} else {
   t.market.trade.until=gomokuResumeAt(t.market.trade.until,stop,now)
  }
 }
 if !t.deadline.IsZero(){
  // Existing consumed counters are restored as well. A checkpoint taken
  // between crossing a threshold and scanning it must not replay it.
  if !t.running(){gomokuReminderDue(t.deadline,now,&t.signupWarned)
  }else if t.plane.deploying{gomokuReminderDue(t.deadline,now,&t.match.prepareWarned)
  }else{gomokuReminderDue(t.deadline,now,&t.warned)}
 }
}

// Startup restores only snapshots that previously passed the group gate,
// additionally checking explicit closures and observed membership changes.
// Missing credentials are filled from a new callback, never from disk.
func (e *gomokuEngine) restoreTables() {
 e.activeSaves=make(map[gomokuKey]bool)
 e.badSaves=make(map[gomokuKey]bool)
 e.pushRefreshAt=make(map[string]time.Time)
 e.resumeFailed=e.stats==nil || e.access==nil
 if e.resumeFailed{return}
 var stop time.Time
 pending:=make(map[gomokuKey]savedGroup)
 if err:=e.stats.db.View(func(tx *bbolt.Tx)error{
  root:=tx.Bucket(gomokuLiveBucket);if root==nil{return nil}
  if raw:=root.Get(gomokuLiveClock);raw!=nil{if err:=stop.UnmarshalBinary(raw);err!=nil{return err}}
  return root.ForEach(func(robot,value []byte)error{
   if value!=nil || len(robot)==0 || !gomokuValidOwnerID(string(robot)){return nil}
   return root.Bucket(robot).ForEach(func(group,data []byte)error{
    k:=gomokuKey{robot:string(robot),group:string(group)}
    if k.group==""||!gomokuValidOwnerID(k.group){return nil}
    var v savedGroup
    if data==nil||gob.NewDecoder(bytes.NewReader(data)).Decode(&v)!=nil||v.Version!=gomokuLiveVersion||stop.IsZero(){e.badSaves[k]=true;return nil}
    pending[k]=v
    return nil
   })
  })
 });err!=nil{e.resumeFailed=true;e.audit.record("live_read_failed");return}
 now:=time.Now()
 writes:=make(map[gomokuKey][]byte)
 for k,v:=range pending{
  on,known,err:=e.access.stored(k)
  if err!=nil{e.badSaves[k]=true;continue}
  epoch,err:=e.access.tableEpoch(k)
  if err!=nil{e.badSaves[k]=true;continue}
  if known&&!on||v.Epoch!=epoch{writes[k]=nil;continue}
  rooms:=make(map[gomokuKey]*gomokuRoom)
  specs:=make(map[gomokuKey]boardSpecRequest)
  good:=true;running:=0
  for _,saved:=range v.Tables{
   t:=saved.table();if t==nil{good=false;break}
   key:=k;key.game=t.game
   if rooms[key]!=nil{good=false;break}
   if t.running(){running++}
   t.resumeClock(stop,now)
   rooms[key]=&gomokuRoom{table:t}
  }
  for game,s:=range v.Specs{
   key:=k;key.game=game
   if !usesBoardSpec(game)||rooms[key]!=nil||s.Host==""||!gomokuSafeFragment(s.Host)||s.LobbyID==""||s.Expires.IsZero()||s.MineMode>minePoints||game!=mineChess&&s.MineMode!=mineNoMode{good=false;break}
   specs[key]=boardSpecRequest{host:s.Host,lobbyID:s.LobbyID,expires:gomokuResumeAt(s.Expires,stop,now),mineMode:s.MineMode}
  }
  if !good||running>1||running==1&&len(rooms)+len(specs)!=1||v.empty(){e.badSaves[k]=true;continue}
  for key,r:=range rooms{e.rooms[key]=r};for key,p:=range specs{e.specRequests[key]=p}
  restored:=e.savedGroup(k);restored.Epoch=epoch
  data,err:=gomokuEncodeLive(restored)
  if err!=nil{e.resumeFailed=true;break}
  writes[k]=data
 }
 if !e.resumeFailed && len(writes)>0{
  if err:=e.stats.db.Update(func(tx *bbolt.Tx)error{
   for k,data:=range writes{if err:=gomokuPutLive(tx,k,data);err!=nil{return err}}
   return gomokuPutCheckpoint(tx,now)
  });err!=nil{e.resumeFailed=true}
 }
 if e.resumeFailed{
  clear(e.rooms);clear(e.specRequests)
  e.audit.record("live_restore_failed");return
 }
 for k,data:=range writes{if data!=nil{e.activeSaves[k]=true;e.access.setMemory(k,true,time.Time{})}}
 if len(e.badSaves)>0{e.audit.record("live_snapshot_invalid")}
 e.nextSaveClock=now.Add(gomokuLiveCheckpoint)
}

func(e *gomokuEngine) checkpointTables(now time.Time,force bool){
 if e.resumeFailed||e.stats==nil||len(e.activeSaves)==0||!force&&now.Before(e.nextSaveClock){return}
 e.nextSaveClock=now.Add(gomokuLiveCheckpoint)
 if err:=e.stats.db.Update(func(tx *bbolt.Tx)error{return gomokuPutCheckpoint(tx,now)});err!=nil{e.audit.record("live_checkpoint_failed")}
}

type gomokuTableChange struct {
 group gomokuKey
 rounds []gomokuNotice
 jobs []gomokuPushJob
}

// One scope per group, under e.mu. Persist changes before replying or exposing
// push jobs; on IO failure restore the prior in-memory game and discard notices.
func(e *gomokuEngine) changeTables(key gomokuKey,run func())bool{
 key=gomokuAccessKey(key)
 if e.resumeFailed||e.stats==nil||e.badSaves[key]{return false}
 if e.tableChange!=nil{if e.tableChange.group!=key{return false};run();return true}
 type backup struct{room *gomokuRoom; state *gomokuTable; latest gomokuNotice; spec boardSpecRequest; hasSpec bool}
 copies:=make(map[chessKind]backup)
 for _,game:=range chessKinds{
  k:=key;k.game=game;r:=e.rooms[k];p,ok:=e.specRequests[k]
  b:=backup{room:r,spec:p,hasSpec:ok}
  if r!=nil{b.state=r.table.clone();b.latest=r.latest}
  copies[game]=b
 }
 before:=e.savedGroup(key)
 // savedTable normally borrows Go's history map; the before-image must own it.
 for i:=range before.Tables{v:=&before.Tables[i];if v.Game==weiqiChess{v.WeiqiHistory=copies[v.Game].state.weiqiHistory}}
 c:=&gomokuTableChange{group:key}
 e.tableChange=c
 defer func(){e.tableChange=nil}()
 run()
 e.tableChange=nil
 after:=e.savedGroup(key)
 if !reflect.DeepEqual(before,after)||len(c.rounds)>0{
  var data []byte
  var err error
  after.Epoch,err=e.access.tableEpoch(key)
  if err==nil{data,err=gomokuEncodeLive(after)}
  if err==nil{err=e.stats.db.Update(func(tx *bbolt.Tx)error{
   for _,n:=range c.rounds{k:=key;k.game=n.game;if err:=gomokuRecordRound(tx,k,n);err!=nil{return err}}
   if err:=gomokuPutLive(tx,key,data);err!=nil{return err}
   return gomokuPutCheckpoint(tx,time.Now())
  })}
  if err!=nil{
   for _,game:=range chessKinds{
    k:=key;k.game=game;b:=copies[game]
    if r:=e.rooms[k];r!=nil&&r.table!=nil{r.table.stopPendingPush()}
    if b.room==nil{delete(e.rooms,k)}else{
     if b.state!=nil{b.state.stopPendingPush()}
     b.room.table,b.room.latest=b.state,b.latest;e.rooms[k]=b.room
    }
    if b.hasSpec{e.specRequests[k]=b.spec}else{delete(e.specRequests,k)}
   }
   e.audit.record("live_commit_failed")
   return false
  }
  if data==nil{delete(e.activeSaves,key)}else{e.activeSaves[key]=true}
 }
 for _,job:=range c.jobs{e.enqueueTimer(job)}
 return true
}

// Drop durable records before destructive administration reports success. An
// owner can also clear a record from an incompatible or damaged snapshot.
func(e *gomokuEngine) purgeSavedTables(k gomokuKey,all bool)bool{
 if e.stats==nil{return false}
 if err:=e.stats.db.Update(func(tx *bbolt.Tx)error{
  if !all{return gomokuPutLive(tx,k,nil)}
  root:=tx.Bucket(gomokuLiveBucket);if root!=nil && root.Bucket([]byte(k.robot))!=nil{return root.DeleteBucket([]byte(k.robot))}
  return nil
 });err!=nil{e.audit.record("live_purge_failed");return false}
 for key:=range e.activeSaves{if key.robot==k.robot&&(all||key.group==k.group){delete(e.activeSaves,key)}}
 for key:=range e.badSaves{if key.robot==k.robot&&(all||key.group==k.group){delete(e.badSaves,key)}}
 return true
}

// Hydrate active-push auth from a fresh callback for this same robot only.
// An enable event may not carry a robot; subsequent messages can hydrate it.
func(e *gomokuEngine) refreshSavedPush(bee *BeeAPI,robot string){
 if robot==""||!gomokuValidOwnerID(robot){return}
 matches:=func(k gomokuKey,r *gomokuRoom)bool{
  return k.robot==robot&&gomokuQQID(k.group)&&r.table!=nil&&!r.table.pushAuth.valid()&&e.groupPushContext(k)!=nil
 }
 e.mu.Lock()
 now:=time.Now()
 if now.Before(e.pushRefreshAt[robot]){e.mu.Unlock();return}
 need:=false
 for k,r:=range e.rooms{if matches(k,r){need=true;break}}
 if need{e.pushRefreshAt[robot]=now.Add(15*time.Second)}
 stop:=e.stop
 e.mu.Unlock()
 if !need{return}
 auth:=gomokuReadPushAuth(bee);if !auth.valid(){return}
 e.mu.Lock();defer e.mu.Unlock()
 if e.stop!=stop{return}
 for k,r:=range e.rooms{if matches(k,r){r.table.pushAuth=auth}}
}
