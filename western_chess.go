package main

import "time"

const (wPawn=1; wKnight=2; wBishop=3; wRook=4; wQueen=5; wKing=6)
type westernBoard struct {cells [64]int8; castle uint8; ep int; half int; last int; moves int}
type westernPosition struct {cells [64]int8; castle uint8; ep int; side gomokuStone}
func westernInitial() westernBoard {b:=westernBoard{castle:15,ep:-1,last:-1};for x,p:=range [...]int8{4,2,3,5,6,3,2,4}{b.cells[x]=p;b.cells[8+x]=1;b.cells[48+x]=-1;b.cells[56+x]=-p};return b}
func westernSign(s gomokuStone)int8{if s==gomokuBlack{return 1};return -1}
func wIndex(p gomokuPoint) int{return p.y*8+p.x}
func (b westernBoard) clearPath(a,z int)bool{ax,ay,zx,zy:=a%8,a/8,z%8,z/8;dx,dy:=xiangqiSign(zx-ax),xiangqiSign(zy-ay);for x,y:=ax+dx,ay+dy;x!=zx||y!=zy;x,y=x+dx,y+dy{if b.cells[y*8+x]!=0{return false}};return true}
func (b westernBoard) attacks(a,z int)bool{if a==z||b.cells[a]==0{return false};dx,dy:=xiangqiAbs(a%8-z%8),xiangqiAbs(a/8-z/8); switch xiangqiAbs(int(b.cells[a])){case wPawn:return dx==1&&z/8-a/8==xiangqiSign(int(b.cells[a]));case wKnight:return dx*dy==2;case wBishop:return dx==dy&&b.clearPath(a,z);case wRook:return (dx==0||dy==0)&&b.clearPath(a,z);case wQueen:return (dx==dy||dx==0||dy==0)&&b.clearPath(a,z);case wKing:return max(dx,dy)==1};return false}
func (b westernBoard) attacked(z int, by int8)bool{for i,p:=range b.cells{if p*by>0&&b.attacks(i,z){return true}};return false}
func (b westernBoard) check(side int8)bool{for i,p:=range b.cells{if p==side*wKing{return b.attacked(i,-side)}};return true}
func westernCastleMask(square int)uint8{switch square{case 0:return 1;case 7:return 2;case 56:return 4;case 63:return 8};return 0}
func (b westernBoard) move(a,z int,side int8,prom byte)(westernBoard,bool){
 if a==z{return b,false};p,q:=b.cells[a],b.cells[z];if p*side<=0||q*side>0||q==-side*wKing{return b,false}
 role:=xiangqiAbs(int(p)); n:=b;n.ep=-1; n.half++;n.moves++;n.last=z
 if role==wPawn {
  n.half=0;delta:=int(side)*8;home:=1;if side<0{home=6}
  switch {case a%8==z%8&&q==0&&z-a==delta:
  case a%8==z%8&&q==0&&z-a==2*delta&&a/8==home&&b.cells[a+delta]==0:n.ep=a+delta
  case b.attacks(a,z)&&q!=0:
  case b.attacks(a,z)&&z==b.ep&&b.cells[z-delta]==-side*wPawn:n.cells[z-delta]=0
  default:return b,false}
  if z/8==0||z/8==7 { switch prom {case 0,'q':p=side*wQueen;case 'r':p=side*wRook;case 'b':p=side*wBishop;case 'n':p=side*wKnight;default:return b,false} }else if prom!=0{return b,false}
 }else{
  if prom!=0{return b,false}
  if role==wKing&&a/8==z/8&&xiangqiAbs(a-z)==2 {
   base:=0;if side<0{base=56};if a!=base+4||b.check(side){return b,false}
   rook,step:=base,-1;if z>a{rook,step=base+7,1}
   if b.castle&westernCastleMask(rook)==0||b.cells[rook]!=side*wRook||!b.clearPath(a,rook){return b,false}
   mid:=b;mid.cells[a],mid.cells[a+step]=0,p;if mid.check(side){return b,false};n.cells[rook],n.cells[a+step]=0,side*wRook
  }else if !b.attacks(a,z){return b,false}
 }
 if q!=0{n.half=0};n.castle &^= westernCastleMask(a)|westernCastleMask(z)
 if role==wKing {if side>0{n.castle &^= 3}else{n.castle &^=12}}
 n.cells[a],n.cells[z]=0,p
 if n.check(side){return b,false};return n,true
}
func (b westernBoard) position(s gomokuStone) westernPosition {
 p:=westernPosition{b.cells,b.castle,-1,s};if b.ep>=0 {sign:=westernSign(s);for _,dx:=range [...]int{-1,1}{x:=b.ep%8+dx;y:=b.ep/8-int(sign);if x<0||x>7||y<0||y>7{continue};a:=y*8+x;if b.cells[a]==sign*wPawn {if _,ok:=b.move(a,b.ep,sign,0);ok {p.ep=b.ep}}}};return p
}
func (b westernBoard) hasMove(s int8)bool{for a,p:=range b.cells{if p*s>0{for z:=range b.cells{if _,ok:=b.move(a,z,s,0);ok{return true}}}};return false}
func (b westernBoard) dead()bool{
 bishops,knights,parity:=0,0,-1
 for i,p:=range b.cells{switch xiangqiAbs(int(p)){case 0,wKing:case wKnight:knights++;case wBishop:bishops++;v:=(i%8+i/8)%2;if parity>=0&&parity!=v{return false};parity=v;default:return false}}
 return knights+bishops<=1||knights==0
}
func (e *gomokuEngine) claimWesternDraw(key gomokuKey,r *gomokuRoom,now time.Time,s gomokuStone,c gomokuCommand) gomokuNotice {
 t:=r.table; fail:=func(text string)gomokuNotice{return gomokuNotice{game:key.game,text:text}}
 if s!=t.turn{return fail("仅轮到的一方可以申请规则和棋。")}
 b:=t.western;count:=t.westernHistory[b.position(s)]
 if c.args!=""{if !c.valid{return fail("格式：国际象棋判和 E2E4（可省略拟走的着法）。")};next,ok:=b.move(wIndex(c.from),wIndex(c.pos),westernSign(s),c.promotion);if !ok{return fail("拟走的着法不合法。")};b=next;count=t.westernHistory[b.position(s.other())]+1}
 if count>=3||b.half>=100{return e.settle(key,r,now,"规则和棋申请成立（三次重复或五十回合）。",0)};return fail("尚不满足三次重复或五十回合的和棋条件。")
}
func (e *gomokuEngine) playWestern(key gomokuKey,r *gomokuRoom,now time.Time,c gomokuCommand)gomokuNotice{
 t:=r.table;s:=t.turn;sign:=westernSign(s);b,ok:=t.western.move(wIndex(c.from),wIndex(c.pos),sign,c.promotion)
 if !ok{return gomokuNotice{game:key.game,text:"这一步不合法，或走后己方王仍受攻击。"}}
 t.western=b; next:=s.other(); text:=key.game.sideName(s)+"方 "+c.from.String()+" → "+c.pos.String()+"。"
 check:=b.check(-sign);if !b.hasMove(-sign){if check{return e.settle(key,r,now,text+"将死！",s)};return e.settle(key,r,now,text+"逼和。",0)}
 if b.dead(){return e.settle(key,r,now,text+"子力不足，和棋。",0)}
 if b.half==0{clear(t.westernHistory)};pos:=b.position(next);t.westernHistory[pos]++
 if t.westernHistory[pos]>=5||b.half>=150{return e.settle(key,r,now,text+"五次重复或七十五回合，自动和棋。",0)}
 if check{text+="将军！"};t.turn=next;t.resetTurnClock(now);return t.notice(text)
}
