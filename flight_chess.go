package main

import (
 "fmt"
 "math/rand/v2"
 "time"
)

const flightPlaneCount = 3
const flightStartText = "开始飞行棋"
const flightRollText = "掷骰"
const flightResumeText = "接管飞行棋"

type flightBoard struct {
 count,dice,lastDice,ranks int
 planes [5][flightPlaneCount]int // 0 hangar; 1..flightHomeGate outer track; then home lane
 rank [5]int
 auto [5]bool
}
var flightColors = [...]string{"","红","黄","蓝","绿"}
func flightTarget(p,dice int) (int,bool) {
 if p==flightFinish||dice==0{return p,false}
 if p==0 {return 1,dice==5||dice==6}
 z:=p+dice
 if z>flightFinish {z=2*flightFinish-z}
 if z<flightHomeGate {
  switch {case z==flightExpressFrom:z=flightExpressTo;case z>=5&&(z-1)%4==0:z+=4;if z==flightExpressFrom{z=flightExpressTo}}
 }
 return z,true
}
func (b flightBoard) choices(s gomokuStone) []int { var a []int;for i,p:=range b.planes[s]{if _,ok:=flightTarget(p,b.dice);ok{a=append(a,i)}};return a }
func (b flightBoard) payouts() (amounts [5]int64) {for i:=1;i<=b.count;i++{switch b.rank[i]{case 1:amounts[i]=2000;case 2:amounts[i]=1000;default:amounts[i]=-2000}};return}
func (t *gomokuTable) flightClock(now time.Time) { t.resetTurnClock(now);t.flightAutoAt=time.Time{};if t.flight.auto[t.turn]{t.deadline=time.Time{};t.flightAutoAt=now.Add(2*time.Second)} }
func (t *gomokuTable) flightNext(now time.Time, again bool) {
 t.flight.dice=0
 if again {
  // A bonus roll belongs to the same round and does not renew the manual deadline.
  t.pushBoardURL=""
  if t.flight.auto[t.turn] { t.flightAutoAt=now.Add(2*time.Second) }
  return
 }
 for {t.turn=gomokuStone(int(t.turn)%t.flight.count+1);if t.flight.rank[t.turn]==0{break}}
 t.flightClock(now)
}
func (e *gomokuEngine) handleFlight(key gomokuKey,r *gomokuRoom,now time.Time,user string,c gomokuCommand)gomokuNotice{
 t:=r.table;b:=&t.flight
 fail:=func(s string)gomokuNotice{return gomokuNotice{game:key.game,text:s}}
 var side gomokuStone;for i:=1;i<=b.count;i++{if t.players[i]==user{side=gomokuStone(i)}}
 start:=func()gomokuNotice{t.stopPendingPush();t.turn=1;t.flightClock(now);return t.notice("开局！红方先掷骰。")}
 switch c.kind {
 case gomokuCreate:if t.running(){return t.notice("本群已有飞行棋正在对局。")};return t.notice("飞行棋正在报名。")
 case gomokuView:return t.notice("当前飞行棋桌")
 case gomokuJoin:
  if t.running(){return fail("已开局，不能加入。")};if side!=0{return fail("你已报名。")};b.count++;t.players[b.count]=user;if b.count==4{return start()};return t.notice("已加入。房主现在可以开局，也可以继续等待。")
 case flightStart:
  if t.running(){return fail("已经开局。")};if side!=1{return fail("只有房主可以开局。")};if b.count<2{return fail("至少需要 2 人才能开局。")};return start()
 case gomokuCancel:
  if t.running(){return fail("对局中不能取消。")};if side!=1{return fail("只有房主可以取消报名。")};return r.finish(now,"房主已取消报名，不结算。",0)
 }
 if !t.running()||side==0{return fail("仅本局玩家可在开局后操作。")}
 if b.rank[side]!=0{return fail("你已取得名次，不再行动。")}
 if c.kind==flightResume {
  if !b.auto[side]{return fail("你当前未开启托管。")};b.auto[side]=false;if t.turn==side{t.flightClock(now)};return t.notice(flightColors[side]+"方已恢复手动操作。")
 }
 if t.turn!=side{return fail("还没轮到你。")};if b.auto[side]{return fail("你正在托管，先发送「接管飞行棋」。")}
 switch c.kind {case flightRoll:if b.dice!=0{return fail("已经掷过骰子，请选择可行动的飞机。")};return e.flightStep(key,r,now,-1)
 case flightMove:if !c.valid{return fail(fmt.Sprintf("请输入「飞 1」到「飞 %d」。",flightPlaneCount))};if b.dice==0{return fail("请先发送「掷骰」。")};if _,ok:=flightTarget(b.planes[side][c.pos.x],b.dice);!ok{return fail("这架飞机当前不能行动。")};return e.flightStep(key,r,now,c.pos.x)}
 return fail("发送「飞行棋帮助」查看指令。")
}
func (e *gomokuEngine) flightStep(key gomokuKey,r *gomokuRoom,now time.Time,index int)gomokuNotice{
 t:=r.table;b:=&t.flight;s:=t.turn;color:=flightColors[s]+"方"
 if index<0 {
  b.dice=rand.IntN(6)+1;b.lastDice=b.dice;text:=fmt.Sprintf("%s掷到 %d。",color,b.dice)
  if len(b.choices(s))==0 {t.flightNext(now,b.dice==6);text+="没有可行动的飞机。"}else if b.auto[s]{t.flightAutoAt=now.Add(2*time.Second)}
  return t.notice(text)
 }
 z,_:=flightTarget(b.planes[s][index],b.dice)
 text:=fmt.Sprintf("%s操作了 %d 号飞机。",color,index+1)
 if z==flightFinish{text+="抵达终点！"}
 hits:=0
 if z<=flightHomeGate{for other:=gomokuStone(1);int(other)<=b.count;other++{if other==s{continue};for i,p:=range b.planes[other]{if p>0&&p<=flightHomeGate&&flightTrack(other,p)==flightTrack(s,z){b.planes[other][i]=0;hits++}}}}
 if hits>0{text+=fmt.Sprintf("撞回 %d 架对手飞机。",hits)}
 b.planes[s][index]=z
 finished:=true
 for _,p:=range b.planes[s]{if p!=flightFinish{finished=false;break}}
 if finished{
  b.ranks++;b.rank[s]=b.ranks;text+=fmt.Sprintf("取得第 %d 名。",b.ranks)
  if b.ranks==1&&b.count<4||b.ranks==2{return e.settle(key,r,now,text+"本局结束。",0)}
 }
 t.flightNext(now,b.dice==6&&b.rank[s]==0)
 return t.notice(text)
}
func (e *gomokuEngine) advanceFlight(key gomokuKey,r *gomokuRoom,now time.Time)bool{
 t:=r.table;b:=&t.flight;s:=t.turn
 if !b.auto[s]{
  if now.Before(t.deadline){return false}
  b.auto[s]=true;t.flightClock(now);t.flightPushAt=now.Add(20*time.Second)
  n:=t.notice(flightColors[s]+"方超时，已进入托管，机器人将代为掷骰和走棋。");n.showBoard=false
  e.enqueueTimer(gomokuPushJob{kind:gomokuPushUpdate,key:key,auth:t.pushAuth,notice:n,expires:now.Add(10*time.Second)})
 }
 if now.Before(t.flightAutoAt){return true}
 index:=-1
 if b.dice!=0{choices:=b.choices(s);index=choices[rand.IntN(len(choices))]}
 n:=e.flightStep(key,r,now,index)
 if n.stage==gomokuFinished {e.enqueueTimer(gomokuPushJob{kind:gomokuPushTimeout,key:key,auth:t.pushAuth,notice:n,expires:now.Add(30*time.Second)})
 }else if !b.auto[t.turn]||now.After(t.flightPushAt){
  t.flightPushAt=now.Add(20*time.Second);n.showBoard=false
  e.enqueueTimer(gomokuPushJob{kind:gomokuPushUpdate,key:key,auth:t.pushAuth,notice:n,expires:now.Add(8*time.Second)})
 }
 return true
}
