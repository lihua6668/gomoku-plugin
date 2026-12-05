package main

import (
 "context"
 "encoding/binary"
 "encoding/json"
 "errors"
 "sort"
 "time"

 "go.etcd.io/bbolt"
)

// Reserved within each date, outside the legacy robot/group/player tree.
// Real robot IDs cannot contain NUL. Removing an expired date prunes both trees.
const gomokuRoundBucket = "\x00rounds"

var gomokuInvalidRound = errors.New("invalid settled round")

type gomokuRoundPlayer struct {
 ID string
 ZXB int64
}

type gomokuRound struct {
 Game chessKind // Persisted enum: append new kinds without renumbering.
 MarketAdvanced *bool `json:",omitempty"` // Nil for records predating mode labels.
 Started, Ended time.Time
 Players []gomokuRoundPlayer
}

// Derive a single set of signed amounts for both totals and the ledger.
func gomokuMakeRound(game chessKind, n gomokuNotice) (gomokuRound, error) {
 r:=gomokuRound{Game:game,Started:n.startedAt,Ended:n.at}
 count:=2
 win,loss:=chessWinZXB,chessLossZXB
 var amounts [5]int64
 switch game {
 case flightChess: count,amounts=n.flight.count,n.flight.payouts()
 case marketChess:
  count, amounts = n.market.count, n.market.payouts()
  advanced := n.market.housesEnabled
  r.MarketAdvanced = &advanced
 case drinkChallenge: win,loss=drinkWinZXB,drinkLossZXB
 case numberBomb: count=n.bomb.count;win,loss=bombPayout(count)
 }
 if count<2 || count>bombMaxPlayers || (game==flightChess || game==marketChess) && count>=len(amounts) || game==numberBomb && (n.bomb.loser<gomokuBlack || int(n.bomb.loser)>count) {
  return gomokuRound{},gomokuInvalidRound
 }
 for i:=1;i<=count;i++ {
  side:=gomokuStone(i)
  var d int64
  switch {
  case game==flightChess || game==marketChess: d=amounts[i]
  case game==numberBomb:
   d=int64(win);if side==n.bomb.loser {d=-int64(loss)}
  case n.winner==side: d=int64(win)
  case n.winner!=gomokuEmpty: d=-int64(loss)
  }
  r.Players=append(r.Players,gomokuRoundPlayer{ID:n.players[i],ZXB:d})
 }
 if !r.valid() {return gomokuRound{},gomokuInvalidRound}
 return r,nil
}

func (r gomokuRound) valid() bool {
 if r.Game>numberBomb || (r.MarketAdvanced != nil && r.Game != marketChess) || r.Started.IsZero() || r.Ended.Before(r.Started) || len(r.Players)<2 || len(r.Players)>bombMaxPlayers {return false}
 for i,p:=range r.Players {
  if p.ID=="" {return false}
  for _,q:=range r.Players[:i] {if q.ID==p.ID {return false}}
 }
 return true
}

// Must be written in the same transaction as the aggregate game count and totals.
func gomokuSaveRound(day *bbolt.Bucket, key gomokuKey, seq uint64, round gomokuRound) error {
 b:=day
 for _,name:=range [...]string{gomokuRoundBucket,key.robot,key.group} {
  var err error
  b,err=b.CreateBucketIfNotExists([]byte(name));if err!=nil{return err}
 }
 raw,err:=json.Marshal(round);if err!=nil{return err}
 var k [8]byte
 binary.BigEndian.PutUint64(k[:],seq)
 return b.Put(k[:],raw)
}

type gomokuDetailReport struct {
 rounds []gomokuRound
 profiles map[string]gomokuDailyTotal
 missing bool
}

func(s *gomokuStatsStore) readDetail(key gomokuKey,date string)(gomokuDetailReport,error) {
 var report gomokuDetailReport
 if s==nil{return report,gomokuStatsUnavailable}
 err:=s.db.View(func(tx *bbolt.Tx) error {
  day:=tx.Bucket([]byte(date));if day==nil{return nil}
  group:=func(b *bbolt.Bucket)*bbolt.Bucket {
   for _,id:=range [...]string{key.robot,key.group} {if b==nil{return nil};b=b.Bucket([]byte(id))}
   return b
  }
  totals:=group(day);if totals==nil{return nil}
  seq:=totals.Sequence()
  first,_:=totals.Cursor().First()
  report.missing=seq&gomokuStatsLegacyBit!=0 || seq==0 && first!=nil
  if rounds:=group(day.Bucket([]byte(gomokuRoundBucket)));rounds!=nil {
   report.profiles=make(map[string]gomokuDailyTotal)
   if err:=rounds.ForEach(func(_,raw []byte)error {
    var r gomokuRound
    if err:=json.Unmarshal(raw,&r);err!=nil{return err}
    if !r.valid() {return gomokuInvalidRound}
    report.rounds=append(report.rounds,r)
    for _,p:=range r.Players {
     if _,ok:=report.profiles[p.ID];ok{continue}
     var profile gomokuDailyTotal
     // Use the current totals row so later membership events apply to old rounds.
     if raw:=totals.Get([]byte(p.ID));raw!=nil {
      if err:=json.Unmarshal(raw,&profile);err!=nil{return err}
     }
     report.profiles[p.ID]=profile
    }
    return nil
   });err!=nil{return err}
  }
  report.missing=report.missing || (seq &^ gomokuStatsLegacyBit)>uint64(len(report.rounds))
  return nil
 })
 // The sequence breaks ties; use settlement timestamps for the primary order.
 sort.SliceStable(report.rounds,func(i,j int)bool{return report.rounds[i].Ended.Before(report.rounds[j].Ended)})
 return report,err
}

func(e *gomokuEngine) dailyDetail(key gomokuKey,yesterday bool)(string,gomokuDetailReport,context.Context,error) {
 e.mu.Lock()
 defer e.mu.Unlock()
 groupCtx:=e.groupPushContext(key)
 if groupCtx==nil{return "",gomokuDetailReport{},nil,nil}
 date,previous:=gomokuStatsDays(time.Now())
 if yesterday {date=previous}
 report,err:=e.stats.readDetail(key,date)
 if err!=nil{e.audit.record("detail_read_failed")}
 return date,report,groupCtx,err
}
