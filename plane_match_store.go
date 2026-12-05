package main

import (
 "encoding/binary"
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "time"

 "go.etcd.io/bbolt"
)

var planeAdminConfig struct { sync.Mutex; dir, value string }
var planeStoreUnavailable = errors.New("比赛数据库不可用")

func planeLoadAdmin(dir string) {
 planeAdminConfig.Lock(); defer planeAdminConfig.Unlock()
 if dir=="" || dir==planeAdminConfig.dir { return }
 planeAdminConfig.dir,planeAdminConfig.value=dir,""
 if b,err:=os.ReadFile(filepath.Join(dir,"plane_superadmin.txt"));err==nil && len(b)<=gomokuOwnerIDMax+1 {
  if id:=strings.TrimSpace(string(b));gomokuValidOwnerID(id) { planeAdminConfig.value=id }
 }
}
func planeSuperAdmin() string { planeAdminConfig.Lock(); defer planeAdminConfig.Unlock(); return planeAdminConfig.value }
func planeSaveAdmin(s string) error {
 s=strings.TrimSpace(s)
 if !gomokuValidOwnerID(s) { return errors.New("请输入单个有效的超级管理员 ID，或留空后保存。") }
 planeAdminConfig.Lock(); defer planeAdminConfig.Unlock()
 if planeAdminConfig.dir=="" { return planeStoreUnavailable }
 if err:=gomokuWriteSetting(planeAdminConfig.dir,"plane_superadmin.txt",s);err!=nil { return errors.New("超管 ID 保存失败，请检查目录权限。") }
 planeAdminConfig.value=s
 return nil
}
func planeIsOwner(user string) bool { return user!="" && user==gomokuOwnerSetting() }
func planeIsSuper(user string) bool { return planeIsOwner(user) || user!="" && user==planeSuperAdmin() }

func planeOpenMatchDB(dir string)(*bbolt.DB,error){
 if dir=="" {return nil,planeStoreUnavailable}
 if err:=os.MkdirAll(dir,0700);err!=nil{return nil,err}
 return bbolt.Open(filepath.Join(dir,"plane_match.db"),0600,&bbolt.Options{Timeout:time.Second})
}

func (e *gomokuEngine) planeBucket(robot,kind string,write bool, fn func(*bbolt.Bucket)error)error{
 if e.planeDB==nil{return planeStoreUnavailable}
 if write {return e.planeDB.Update(func(tx *bbolt.Tx)error{
  r,err:=tx.CreateBucketIfNotExists([]byte(robot));if err!=nil{return err}
  b,err:=r.CreateBucketIfNotExists([]byte(kind));if err!=nil{return err};return fn(b)
 })}
 return e.planeDB.View(func(tx *bbolt.Tx)error{
  var b *bbolt.Bucket
  if r:=tx.Bucket([]byte(robot));r!=nil{b=r.Bucket([]byte(kind))}
  return fn(b)
 })
}
func(e *gomokuEngine) planeFlag(robot,kind,id string) bool {
 found:=false
 err:=e.planeBucket(robot,kind,false,func(b *bbolt.Bucket)error{found=b!=nil && b.Get([]byte(id))!=nil;return nil})
 return err==nil && found
}
func(e *gomokuEngine) planeSetFlag(robot,kind,id string,on bool) error {
 return e.planeBucket(robot,kind,true,func(b *bbolt.Bucket)error{if on{return b.Put([]byte(id),[]byte{1})};return b.Delete([]byte(id))})
}

// Store compact placements, not derived cells. Revalidate on read before use.
type planeQuestion struct {
 Size boardSpec
 Count uint8
 Planes [3]planePiece
 Author,Name string
}
func(q planeQuestion) board()(planePlacement,bool){
 b:=planePlacement{spec:q.Size,limit:q.Count}
 if !q.Size.valid() || q.Count<2 || q.Count>3 {return b,false}
 for _,p:=range q.Planes[:q.Count] {if b.addModel(gomokuPoint{p.X,p.Y},p.Dir,p.Model)!=""{return b,false}}
 return b,true
}
func planeQuestionKey(id uint64) []byte { var buf [8]byte;binary.BigEndian.PutUint64(buf[:],id);return buf[:] }
func(e *gomokuEngine) planeSubmit(robot,user string,b planePlacement)(id uint64,err error){
 q:=planeQuestion{Size:b.spec,Count:b.count,Planes:b.pieces,Author:user}
 err=e.planeBucket(robot,"questions",true,func(bucket *bbolt.Bucket)error{
  var err error;id,err=bucket.NextSequence();if err!=nil{return err}
  raw,err:=json.Marshal(q);if err!=nil{return err};return bucket.Put(planeQuestionKey(id),raw)
 }); return
}
func(e *gomokuEngine) planeQuestion(robot string,id uint64)(q planeQuestion,err error){
 err=e.planeBucket(robot,"questions",false,func(b *bbolt.Bucket)error{
  if b==nil || b.Get(planeQuestionKey(id))==nil{return errors.New("没有找到该题号。")}
  return json.Unmarshal(b.Get(planeQuestionKey(id)),&q)
 });return
}
func(e *gomokuEngine) planeReview(robot string,id uint64,verb,name string)error{
 return e.planeBucket(robot,"questions",true,func(b *bbolt.Bucket)error{
  key:=planeQuestionKey(id);raw:=b.Get(key);if raw==nil{return errors.New("没有找到该题号。")}
  var q planeQuestion;if json.Unmarshal(raw,&q)!=nil{return errors.New("题目数据损坏。")}
  switch verb {
  case "通过飞机头题":
   if q.Name!=""{return errors.New("此题已通过。")};if _,ok:=q.board();!ok{return errors.New("棋盘不合法，不能通过。")};q.Name=name
   data,err:=json.Marshal(q);if err!=nil{return err};return b.Put(key,data)
  case "驳回飞机头题": if q.Name!=""{return errors.New("已入库题请用删除指令。")}
  case "删除飞机头题": if q.Name==""{return errors.New("待审题请用驳回指令。")}
  default:return errors.New("未知审核操作。")
  }
  return b.Delete(key)
 })
}
type planeQuestionRef struct { id uint64; q planeQuestion }
func(e *gomokuEngine) planeQuestionPage(robot string,after uint64,approved bool, spec boardSpec,count uint8)(out []planeQuestionRef,more bool,err error){
 err=e.planeBucket(robot,"questions",false,func(b *bbolt.Bucket)error{
  if b==nil{return nil};c:=b.Cursor()
  for k,v:=c.Seek(planeQuestionKey(after));k!=nil;k,v=c.Next(){
   if len(k)!=8{continue};id:=binary.BigEndian.Uint64(k);if id<=after{continue}
   var q planeQuestion
   if json.Unmarshal(v,&q)!=nil || (q.Name!="")!=approved || spec!=0 && (q.Size!=spec || q.Count!=count){continue}
   if len(out)==4{more=true;break};out=append(out,planeQuestionRef{id,q})
  }
  return nil
 });return
}
func(q planeQuestion) label(id uint64)string{
 name:=q.Name;if name==""{name="待审"};return fmt.Sprintf("#%d · %s · %s / %d 架",id,name,q.Size.dimensions(),q.Count)
}
