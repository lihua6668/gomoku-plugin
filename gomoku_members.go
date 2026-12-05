package main

import (
 "encoding/json"
 "strings"
 "time"
 "unicode"

 "go.etcd.io/bbolt"
)

func gomokuCleanNickname(raw string) string {
 raw = strings.ReplaceAll(strings.ToValidUTF8(raw, ""), BeeSeparator, " ")
 var b strings.Builder
 count := 0
 for _, r := range raw {
  if unicode.IsControl(r) || unicode.IsSpace(r) || unicode.Is(unicode.Cf,r) { r = ' ' }
  switch r {
  case '<': r = '＜'
  case '>': r = '＞'
  case '\\': r = '＼' // Bee interprets literal Unicode escapes in outgoing content.
  }
  if count==0 && r==' ' { continue }
  b.WriteRune(r)
  count++
  if count==40 { break }
 }
 return strings.TrimSpace(b.String())
}

func gomokuLookupNickname(bee *BeeAPI, id string) string {
 if !gomokuSafeFragment(id) { return "" }
 raw, err := bee.GetUserNickname(id)
 if err != nil { return "" }
 return gomokuCleanNickname(raw)
}

func (e *gomokuEngine) updateMember(key gomokuKey, user string, departed bool, nickname string) {
 e.mu.Lock()
 defer e.mu.Unlock()
 // Match the event's exact robot, group, and user. No inference from SDK lookup failures.
 if e.activeSaves[gomokuAccessKey(key)] {
  e.changeTables(key,func(){
   for _, game := range chessKinds {
    k := key; k.game=game
    if r:=e.rooms[k];r!=nil && r.table!=nil {
     t:=r.table
     for i:=1;i<len(t.players);i++ {
      if t.players[i]!=user {continue}
      t.departed[i]=departed
      if nickname!="" {t.nicknames[i]=nickname}
     }
    }
   }
  })
 }
 if e.stats != nil {
  if err:=e.stats.updateMember(key,user,departed,nickname,time.Now());err!=nil { e.audit.record("stats_member_update_failed") }
 }
}

// Update only rows that already exist. A membership event never creates a result
// or retains profiles of nonparticipants. View first to avoid empty write transactions.
func (s *gomokuStatsStore) updateMember(key gomokuKey,user string,departed bool,nickname string,now time.Time) error {
 today,yesterday:=gomokuStatsDays(now)
 id:=[]byte(user)
 updates:=make(map[string][]byte,2)
 groupBucket:=func(tx *bbolt.Tx,date string)*bbolt.Bucket {
  b:=tx.Bucket([]byte(date))
  for _,part:=range [...]string{key.robot,key.group} {if b==nil{return nil};b=b.Bucket([]byte(part))}
  return b
 }
 if err:=s.db.View(func(tx *bbolt.Tx)error{
  for _,date:=range [...]string{today,yesterday} {
   b:=groupBucket(tx,date);if b==nil{continue}
   raw:=b.Get(id);if raw==nil{continue}
   var row gomokuDailyTotal
   if err:=json.Unmarshal(raw,&row);err!=nil{return err}
   if row.Departed==departed && (nickname=="" || nickname==row.Nickname){continue}
   row.Departed=departed
   if nickname!=""{row.Nickname=nickname}
   data,err:=json.Marshal(row);if err!=nil{return err}
   updates[date]=data
  }
  return nil
 });err!=nil{return err}
 if len(updates)==0{return nil}
 return s.db.Update(func(tx *bbolt.Tx)error{
  for date,raw:=range updates {if err:=groupBucket(tx,date).Put(id,raw);err!=nil{return err}}
  return nil
 })
}
