package main

import (
 "fmt"
 "math/rand/v2"
 "time"
)

type ticBoard struct { cells [3][3]gomokuStone; last gomokuPoint; moves int }
func (e *gomokuEngine) playTic(key gomokuKey,r *gomokuRoom,now time.Time,p gomokuPoint) gomokuNotice {
 t:=r.table; b:=&t.tic; s:=t.turn
 if b.cells[p.y][p.x]!=0 {return gomokuNotice{game:key.game,text:"该位置已有棋子。"}}
 b.cells[p.y][p.x]=s; b.last=p; b.moves++
 text:=fmt.Sprintf("%s 落在 %s。", key.game.sideName(s),p)
 for i:=0;i<3;i++ {if b.cells[i]==[3]gomokuStone{s,s,s} || b.cells[0][i]==s&&b.cells[1][i]==s&&b.cells[2][i]==s {return e.settle(key,r,now,text+"三连获胜！",s)}}
 if b.cells[1][1]==s&&(b.cells[0][0]==s&&b.cells[2][2]==s||b.cells[0][2]==s&&b.cells[2][0]==s) {return e.settle(key,r,now,text+"三连获胜！",s)}
 if b.moves==9 {return e.settle(key,r,now,text+"满盘和棋。",0)}
 t.turn=s.other();t.resetTurnClock(now);return t.notice(text)
}

const ( militaryCols=5; militaryRows=12 )
const (militaryFlag=1; militaryMine=2; militaryBomb=3; militaryEngineer=4)
var militaryNames=[...]string{"","军旗","地雷","炸弹","工兵","排长","连长","营长","团长","旅长","师长","军长","司令"}
type militaryPiece struct {role int; color gomokuStone; open bool}
type militaryBoard struct {cells [militaryRows][militaryCols]militaryPiece; firstColor gomokuStone; last gomokuPoint; moves int}
func extraBounds(p gomokuPoint,w,h int)bool{return p.x>=0&&p.y>=0&&p.x<w&&p.y<h}
func militaryCamp(p gomokuPoint) bool {y:=min(p.y,11-p.y); return (y==2||y==4)&&(p.x==1||p.x==3)||y==3&&p.x==2}
func militaryHQ(p gomokuPoint) bool {return (p.y==0||p.y==11)&&(p.x==1||p.x==3)}
func militaryInitial() militaryBoard {
 var b militaryBoard; var deck []militaryPiece
 for c:=gomokuBlack;c<=gomokuWhite;c++ {for role,n:=range []int{0,1,3,2,3,3,3,2,2,2,2,1,1} {for i:=0;i<n;i++ {deck=append(deck,militaryPiece{role:role,color:c})}}}
 rand.Shuffle(len(deck),func(i,j int){deck[i],deck[j]=deck[j],deck[i]})
 i:=0;for y:=range b.cells {for x:=range b.cells[y] {if !militaryCamp(gomokuPoint{x,y}) {b.cells[y][x]=deck[i];i++}}};return b
}
func (b militaryBoard) public() militaryBoard {for y:=range b.cells {for x,p:=range b.cells[y] {if p.role!=0&&!p.open {b.cells[y][x]=militaryPiece{role:-1}}}};return b}
func (b *militaryBoard) color(side gomokuStone) gomokuStone {if side==gomokuBlack{return b.firstColor};if b.firstColor==0{return 0};return b.firstColor.other()}
func militaryRail(a,b gomokuPoint) bool {
 if !extraBounds(b,5,12)||xiangqiAbs(a.x-b.x)+xiangqiAbs(a.y-b.y)!=1{return false}
 if a.y==b.y {return a.y==1||a.y==5||a.y==6||a.y==10}
 if min(a.y,b.y)==5 {return a.x%2==0}
 return (a.x==0||a.x==4)&&min(a.y,b.y)>=1&&max(a.y,b.y)<=10
}
func (b *militaryBoard) legal(a,z gomokuPoint,color gomokuStone) bool {
 if a==z||color==0{return false}; p,q:=b.cells[a.y][a.x],b.cells[z.y][z.x]
 if !p.open||p.color!=color||p.role<=militaryMine||militaryHQ(a)||q.role!=0&&(!q.open||q.color==color||militaryCamp(z)){return false}
 dx,dy:=xiangqiAbs(a.x-z.x),xiangqiAbs(a.y-z.y)
 if dx+dy==1 && !(a.y!=z.y&&min(a.y,z.y)==5&&a.x%2!=0) || dx==1&&dy==1&&(militaryCamp(a)||militaryCamp(z)){return true}
 if p.role!=militaryEngineer {
  if dx!=0&&dy!=0{return false};sx,sy:=xiangqiSign(z.x-a.x),xiangqiSign(z.y-a.y)
  for cur:=a;cur!=z; {next:=gomokuPoint{cur.x+sx,cur.y+sy};if !militaryRail(cur,next)||next!=z&&b.cells[next.y][next.x].role!=0{return false};cur=next};return true
 }
 var seen [12][5]bool;seen[a.y][a.x]=true;queue:=[]gomokuPoint{a}
 for len(queue)>0 {cur:=queue[0];queue=queue[1:];for _,d:=range [...]gomokuPoint{{1,0},{-1,0},{0,1},{0,-1}} {n:=gomokuPoint{cur.x+d.x,cur.y+d.y};if !militaryRail(cur,n)||seen[n.y][n.x]{continue};if n==z{return true};seen[n.y][n.x]=true;if b.cells[n.y][n.x].role==0{queue=append(queue,n)}}};return false
}
func (b *militaryBoard) hasAction(side gomokuStone) bool {
 for y,row:=range b.cells {for x,p:=range row {if p.role!=0&&!p.open{return true};if p.open&&p.color==b.color(side){for zy:=0;zy<12;zy++ {for zx:=0;zx<5;zx++ {if b.legal(gomokuPoint{x,y},gomokuPoint{zx,zy},p.color){return true}}}}}};return false
}
func (e *gomokuEngine) playMilitary(key gomokuKey,r *gomokuRoom,now time.Time,c gomokuCommand) gomokuNotice {
 t:=r.table;b:=&t.military;s:=t.turn;z:=c.pos
 invalid:=func(text string)gomokuNotice{return gomokuNotice{game:key.game,text:text}}
 var text string
 if c.kind==militaryFlip {
  p:=&b.cells[z.y][z.x];if p.role==0||p.open{return invalid("该位置没有未翻开的棋子。")};p.open=true
  text=fmt.Sprintf("翻开 %s：%s方%s。",z,jungleChess.sideName(p.color),militaryNames[p.role]);if b.firstColor==0 {b.firstColor=p.color;if s==gomokuWhite {b.firstColor=p.color.other()};text+="阵营已确定。"}
 }else{
  a:=c.from;if !b.legal(a,z,b.color(s)){return invalid("这步不合法。只能移动己方明棋；行营中的棋子不能被吃。")}
  p,q:=b.cells[a.y][a.x],b.cells[z.y][z.x];b.cells[a.y][a.x]=militaryPiece{}
  text=fmt.Sprintf("%s %s → %s。",militaryNames[p.role],a,z)
  switch {case q.role==militaryFlag: b.cells[z.y][z.x]=p;b.last=z;b.moves++;return e.settle(key,r,now,text+"夺得军旗！",s)
  case q.role==0: b.cells[z.y][z.x]=p
  case p.role==militaryBomb||q.role==militaryBomb||p.role==q.role: b.cells[z.y][z.x]=militaryPiece{};text+="双方棋子同归于尽。"
  case q.role==militaryMine&&p.role==militaryEngineer||q.role!=militaryMine&&p.role>q.role: b.cells[z.y][z.x]=p;text+="吃掉"+militaryNames[q.role]+"。"
  default:text+="进攻方棋子被吃。"}
 }
 b.last=z;b.moves++; if !b.hasAction(s.other()){return e.settle(key,r,now,text+"对方无棋可翻或可走。",s)}
 t.turn=s.other();t.resetTurnClock(now);return t.notice(text)
}
