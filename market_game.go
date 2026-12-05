package main

import (
 "fmt"
 "math/rand/v2"
 "sort"
 "time"
)

const (
 marketRounds = 20
 marketStandardCash = 1200
 marketAdvancedCash = 10000
 marketMaxHouseLevel = 5
 marketLapCash = 200
 marketAutoDelay = 3 * time.Second
 marketFirstZXB = 3000
 marketSecondZXB = 1000 // Only awarded in four-player games.
 marketOtherZXB = -2000
)

type marketTile struct { name string; cost, rent int }

const marketSideSteps = 7 // Seven moves per edge on the 8×8 perimeter.

// Zero-price stops are the entrance, event stops, or rest stops.
var marketTiles = [4 * marketSideSteps]marketTile{
 {"坊门",0,0}, {"油纸伞铺",200,80}, {"竹编小铺",220,90}, {"花灯铺",240,100},
 {"机缘",0,0}, {"春风茶肆",300,140}, {"锦绣布庄",360,170}, {"白石桥市",400,210},
 {"机缘",0,0}, {"桂花糕坊",280,120}, {"香囊铺",320,150}, {"杏林药铺",340,160},
 {"听雨书斋",380,190}, {"机缘",0,0}, {"凉亭歇脚",0,0}, {"桃花酒馆",420,230},
 {"青瓷窑坊",440,250}, {"纸鸢工坊",350,165}, {"机缘",0,0}, {"长街客栈",460,270},
 {"浮香花坊",370,180}, {"柳岸歇脚",0,0}, {"明月画廊",480,290}, {"机缘",0,0},
 {"雕漆木坊",450,260}, {"金桂戏台",500,320}, {"绢扇铺",490,305}, {"琉璃商行",520,340},
}

func (t marketTile) event() bool { return t.cost == 0 && t.name == "机缘" }

var marketEvents = [...]struct { text string; cash int }{
 {"灯会分红",180},{"受赠锦囊",120},{"替人捎信",80},{"修补货架",-100},{"捐修石桥",-140},{"游园赏灯",0},
}

type marketPlayer struct {
 pos, cash, out, rank int // out is elimination order, zero while still in play
 auto bool
}

type marketBoard struct {
 count, round, dice int
 player [5]marketPlayer
 owner [len(marketTiles)]gomokuStone
 houseLevel [len(marketTiles)]uint8
 housePaid [len(marketTiles)][marketMaxHouseLevel]uint16
 mortgage [len(marketTiles)]int
 phase marketPhase
 pendingRent, bid int
 bidder gomokuStone
 trade marketTrade
 housesEnabled bool // Fixed at table creation. Only advanced tables build houses.
 offer bool
 last string
}

func (b *marketBoard) currentRent(pos int) int {
 if b.mortgage[pos]!=0 {return 0}
 return marketTiles[pos].rent * (1 + int(b.houseLevel[pos]))
}

// Used by both manual and managed turns after landing on a plot they own.
func (b *marketBoard) buildHouse(side gomokuStone) string {
 p := &b.player[side]
 if b.mortgage[p.pos]!=0 {return "自家地块已抵押，不能升级。"}
 level := b.houseLevel[p.pos]
 if level >= marketMaxHouseLevel {
  return fmt.Sprintf("房屋已到 %d 级，当前租金 %d 银两。", level, b.currentRent(p.pos))
 }
 nextLevel := level + 1
 cost := marketTiles[p.pos].cost * int(nextLevel)
 discount := ""
 if b.regionComplete(p.pos,side) {cost=cost*4/5;discount="成套经营享八折，"}
 if p.cash < cost {
  return fmt.Sprintf("升到 %d 级需 %d 银两，现金不足，保留 %d 级。", nextLevel, cost, level)
 }
 p.cash -= cost
 b.houseLevel[p.pos] = nextLevel
 b.housePaid[p.pos][level] = uint16(cost)
 return fmt.Sprintf("%s自动花 %d 银两将房屋升到 %d 级，当前租金 %d 银两。", discount, cost, nextLevel, b.currentRent(p.pos))
}

func (b *marketBoard) assets(s gomokuStone) (int, int) {
 total, plots := b.player[s].cash, 0
 for i, owner := range b.owner {
  if owner != s {
   continue
  }
  total += b.plotValue(i) - b.mortgage[i]
  plots++
 }
 return total, plots
}

func (b *marketBoard) assignRanks() gomokuStone {
 sides := make([]gomokuStone,0,b.count)
 for s:=gomokuBlack; int(s)<=b.count; s++ { sides=append(sides,s) }
 sort.Slice(sides,func(i,j int) bool {
  a,c:=sides[i],sides[j]
  p,q:=b.player[a],b.player[c]
  if p.out!=q.out { return p.out==0 || q.out!=0 && p.out>q.out }
  x,_:=b.assets(a); y,_:=b.assets(c)
  if x!=y { return x>y }
  if p.cash!=q.cash { return p.cash>q.cash }
  return a<c
 })
 for i,s:=range sides { b.player[s].rank=i+1 }
 return sides[0]
}

func (b marketBoard) payouts() (d [5]int64) {
 for s:=1; s<=b.count; s++ {
  switch {
  case b.player[s].rank==0:
  case b.player[s].rank==1: d[s]=marketFirstZXB
  case b.count==4 && b.player[s].rank==2: d[s]=marketSecondZXB
  default: d[s]=marketOtherZXB
  }
 }
 return
}

func isMarketAction(c gomokuCommandKind) bool { return c >= marketStart && c <= marketResume || isMarketFinance(c) }
func isMarketFinance(c gomokuCommandKind) bool { return c >= marketMortgage && c <= marketReject }

func (t *gomokuTable) signupStartCommand() (string,bool) {
 if !t.running() {
  switch t.game {
  case flightChess:return flightStartText,t.flight.count>=2 && t.flight.count<4
  case marketChess:return marketStartText,t.market.count>=2 && t.market.count<4
  case numberBomb:return bombStartText,t.bomb.count>=bombMinPlayers && t.bomb.count<bombMaxPlayers
  case planeMatchChess:return matchStart,t.match.phase==matchSignup && t.players[2]!=""
  }
 }
 return "",false
}

func (t *gomokuTable) marketClock(now time.Time) {
 t.resetTurnClock(now)
 t.marketAutoAt=time.Time{}
 if t.market.player[t.turn].auto { t.marketAutoAt=now.Add(marketAutoDelay) }
}

func (b *marketBoard) initialCash() int {
 if b.housesEnabled {
  return marketAdvancedCash
 }
 return marketStandardCash
}

func (t *gomokuTable) startMarket(now time.Time) gomokuNotice {
 t.stopPendingPush()
 t.turn, t.market.round = gomokuBlack, 1
 cash := t.market.initialCash()
 for i := 1; i <= t.market.count; i++ {
  t.market.player[i].cash = cash
 }
 t.marketClock(now)
 text := fmt.Sprintf("坊门已开！每人领 %d 银两，房主先掷骰。", cash)
 if t.market.housesEnabled {
  text += fmt.Sprintf("停在自家地块时自动缴费盖房，最高 %d 级。", marketMaxHouseLevel)
 }
 return t.notice(text)
}

func (e *gomokuEngine) handleMarket(key gomokuKey,r *gomokuRoom, now time.Time,user string,c gomokuCommand) gomokuNotice {
 t:=r.table
 b:=&t.market
 fail := func(s string) gomokuNotice {
  return gomokuNotice{game: marketChess, market: marketBoard{housesEnabled: b.housesEnabled}, text: s}
 }
 var side gomokuStone
 for s:=gomokuBlack;int(s)<=b.count;s++ {if t.players[s]==user {side=s;break}}
 switch c.kind {
 case gomokuView:
  if b.last!="" {return t.notice(b.last)}
  return t.notice("当前坊市地图。")
 case gomokuCreate:
  name := marketModeName(b.housesEnabled)
  if t.running() {
   return fail("本群已有一桌「"+name+"」正在进行，请发送「查看大富翁」。")
  }
  return t.notice("本群已有一桌「"+name+"」正在报名，点击「加入」或发送「加入大富翁」入席。")
 case gomokuJoin:
  if t.running() {return fail("坊市已开，不能再加入。")}
  if side!=0 {return fail("你已报名。")}
  b.count++
  t.players[b.count]=user
  if b.count==4 {return t.startMarket(now)}
  return t.notice("已加入，房主现在可以开局，也可以继续等待。")
 case marketStart:
  if t.running() {return fail("已经开局。")}
  if side!=gomokuBlack {return fail("只有房主可以开局。")}
  if b.count<2 {return fail("至少需要 2 人才能开局。")}
  return t.startMarket(now)
 case gomokuCancel:
  if t.running() {return fail("开局后不能取消。")}
  if side!=gomokuBlack {return fail("只有房主可以取消报名。")}
  return r.finish(now,"房主已取消报名，不结算。",0)
 }
 if !t.running() || side==0 {return fail("只有本局玩家可在开局后操作。")}
 p:=&b.player[side]
 if p.out!=0 {return fail("你已破产出局，可以查看坊市地图。")}
 if isMarketFinance(c.kind) {return e.handleMarketFinance(key,r,now,side,c,fail)}
 if b.phase!=marketFree {return fail("正在处理租金或拍卖，请发送「查看大富翁」查看进度。")}
 if c.kind==marketResume {
  if !p.auto {return fail("你当前未开启托管。")}
  p.auto=false
  if t.turn==side {t.marketClock(now)}
  return t.notice(marketSide(side)+"已恢复手动操作。")
 }
 if t.turn!=side {return fail("还没轮到你。")}
 if p.auto {return fail("你正在托管，请先发送「接管大富翁」。")}
 switch c.kind {
 case marketRoll:
  if b.offer {return fail("已掷过骰。请先选择「买地」或「跳过」。")}
  return e.marketMove(key,r,now,rand.IntN(6)+1,"")
 case marketBuy,marketSkip:
  if !b.offer {return fail("当前没有可购买的地块，请先掷骰。")}
  if c.kind==marketBuy {return e.marketBuyPlot(key,r,now)}
  return e.marketStartAuction(key,r,now,marketSide(side)+"放弃购入「"+marketTiles[p.pos].name+"」。")
 }
 return fail("发送「大富翁帮助」查看指令。")
}

func (e *gomokuEngine) marketMove(key gomokuKey,r *gomokuRoom,now time.Time,dice int,prefix string) gomokuNotice {
 t:=r.table; b:=&t.market; s:=t.turn; p:=&b.player[s]
 b.trade=marketTrade{}
 b.dice=dice
 steps:=p.pos+dice
 p.pos=steps%len(marketTiles)
 cell:=marketTiles[p.pos]
 text:=fmt.Sprintf("%s%s掷出 %d 点，来到「%s」。",prefix,marketSide(s),dice,cell.name)
 if steps>=len(marketTiles) {
  p.cash+=marketLapCash
  text+=fmt.Sprintf("经坊门领 %d 银两。",marketLapCash)
 }
 switch {
 case cell.cost>0:
  owner:=b.owner[p.pos]
  switch {
  case owner==0:
   if p.auto {text+="此地无主，托管不买地。"} else if p.cash<cell.cost {return e.marketStartAuction(key,r,now,text+"此地无主，银两不足，已跳过。")} else {
    b.offer=true
    b.last=text
    t.pushBoardURL=""
    return t.notice(text)
   }
  case owner==s:
   if b.housesEnabled {
    text += b.buildHouse(s)
   } else {
    text += "到了自家地盘，不付租金。"
   }
  default:
   rent := b.currentRent(p.pos)
   if b.housesEnabled && p.cash<rent && b.hasMortgageable(s) {
    b.phase,b.pendingRent=marketRentRescue,rent
    t.marketPhaseClock(now,marketRescueTime)
    return t.marketNotice(text+"现金不够付租，可手动抵押救急。",true)
   }
   return e.marketPayRent(key,r,now,text,rent)
  }
 case cell.event():
  event:=marketEvents[rand.IntN(len(marketEvents))]
  delta:=max(event.cash,-p.cash)
  p.cash+=delta
  text+=fmt.Sprintf("遇「%s」，银两 %s。",event.text,gomokuSignedZXB(int64(delta)))
 default:
  if p.pos!=0 {text+="在此小憩，无需付费。"}
 }
 return e.marketNext(key,r,now,text)
}

func (e *gomokuEngine) marketBuyPlot(key gomokuKey,r *gomokuRoom,now time.Time) gomokuNotice {
 t:=r.table; b:=&t.market; s:=t.turn; p:=&b.player[s]
 cell:=marketTiles[p.pos]
 p.cash-=cell.cost
 b.owner[p.pos]=s
 return e.marketNext(key,r,now,fmt.Sprintf("%s花 %d 银两买下「%s」，往后可收租 %d 银两。",marketSide(s),cell.cost,cell.name,cell.rent))
}

func (e *gomokuEngine) marketNext(key gomokuKey,r *gomokuRoom,now time.Time,text string) gomokuNotice {
 t:=r.table; b:=&t.market
 b.offer=false
 b.phase,b.pendingRent,b.bid,b.bidder=marketFree,0,0,0
 b.trade=marketTrade{}
 b.last=text
 alive:=0
 for i:=1;i<=b.count;i++ {if b.player[i].out==0 {alive++}}
 if alive==1 {return e.finishMarket(key,r,now,text+"\n坊中仅剩一位商家，结算。")}
 for i:=int(t.turn)+1;i<=b.count;i++ {
  if b.player[i].out==0 {t.turn=gomokuStone(i);t.marketClock(now);return t.notice(text)}
 }
 if b.round>=marketRounds {return e.finishMarket(key,r,now,text+"\n已满 20 轮，按资产排名。")}
 b.round++
 for i:=1;i<=b.count;i++ {
  if b.player[i].out==0 {t.turn=gomokuStone(i);t.marketClock(now);return t.notice(text)}
 }
 return t.notice(text)
}

func (e *gomokuEngine) finishMarket(key gomokuKey,r *gomokuRoom,now time.Time,text string) gomokuNotice {
 return e.settle(key,r,now,text,r.table.market.assignRanks())
}

// All transitions occur under the engine lock, with no network work here.
func (e *gomokuEngine) advanceMarket(key gomokuKey,r *gomokuRoom,now time.Time) {
 t:=r.table; b:=&t.market; p:=&b.player[t.turn]
 if b.phase!=marketFree {
  if !now.Before(t.deadline) {
   var n gomokuNotice
   if b.phase==marketRentRescue { n=e.marketPayRent(key,r,now,"抵押救急超时。",b.pendingRent) } else { n=e.marketCloseAuction(key,r,now) }
   e.marketPushTransition(key,t,now,n)
  } else if b.phase==marketRentRescue {
   if expires,due:=gomokuReminderDue(t.deadline,now,&t.warned);due {
    n:=t.notice("抵押救急计时提醒。")
    e.enqueueTimer(gomokuPushJob{kind:gomokuPushWarning,key:key,auth:t.pushAuth,notice:n,expires:expires})
   }
  }
  return
 }
 if b.trade.buyer!=0 && !now.Before(b.trade.until) {
  b.trade=marketTrade{}
  b.last="地块报价已到期，未成交。"
 }
 timeout:=!p.auto && !now.Before(t.deadline)
 if !timeout && (!p.auto || now.Before(t.marketAutoAt)) {
  if !p.auto {
   if expires,due:=gomokuReminderDue(t.deadline,now,&t.warned); due {
    e.enqueueTimer(gomokuPushJob{kind:gomokuPushWarning,key:key,auth:t.pushAuth,notice:t.notice("计时提醒。"),boardURL:t.pushBoardURL,boardBrand:t.pushBoardBrand,expires:expires})
   }
  }
  return
 }
 var n gomokuNotice
 prefix:=""
 if timeout {p.auto=true;prefix=marketSide(t.turn)+"超时进入托管。"}
 if b.offer {
  n=e.marketNext(key,r,now,prefix+marketSide(t.turn)+"自动跳过买地。")
 } else {n=e.marketMove(key,r,now,rand.IntN(6)+1,prefix)}
 if timeout || b.phase!=marketFree || n.stage==gomokuFinished || !b.player[t.turn].auto || !now.Before(t.marketPushAt) {
  e.marketPushTransition(key,t,now,n)
 }
}

func (e *gomokuEngine) marketPushTransition(key gomokuKey,t *gomokuTable,now time.Time,n gomokuNotice) {
 if n.stage==gomokuFinished {
  e.enqueueTimer(gomokuPushJob{kind:gomokuPushTimeout,key:key,auth:t.pushAuth,notice:n,expires:now.Add(30*time.Second)})
 } else {
  t.marketPushAt=now.Add(20*time.Second)
  n.showBoard=false
  e.enqueueTimer(gomokuPushJob{kind:gomokuPushUpdate,key:key,auth:t.pushAuth,notice:n,expires:now.Add(8*time.Second)})
 }
}
