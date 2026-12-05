package main

import (
 "fmt"
 "strconv"
 "strings"
 "time"
)

const (
 marketRescueTime = 60 * time.Second
 marketAuctionTime = 30 * time.Second
 marketTradeTime = 30 * time.Second
 marketBidStep = 50
 marketMortgageText = "大富翁抵押"
 marketRedeemText = "大富翁赎回"
 marketDemolishText = "大富翁拆房"
 marketGiveUpText = "大富翁放弃救急"
 marketBidText = "大富翁出价"
 marketSellText = "大富翁出售"
 marketAcceptText = "大富翁接受"
 marketRejectText = "大富翁拒绝"
)

type marketPhase uint8

const (
 marketFree marketPhase = iota
 marketRentRescue
 marketAuction
)

// Rent and auction are mutually exclusive. Their clock is the table deadline.
// A trade is only possible before a roll and has its own earlier-or-equal deadline.
type marketTrade struct {
 pos, price int
 buyer gomokuStone
 until time.Time
 token string
}

var marketFinanceOps = [...]struct {
 kind gomokuCommandKind
 text string
 params bool
}{
 {marketMortgage,marketMortgageText,true}, {marketRedeem,marketRedeemText,true},
 {marketDemolish,marketDemolishText,true}, {marketGiveUp,marketGiveUpText,false},
 {marketBid,marketBidText,true}, {marketSell,marketSellText,true},
 {marketAccept,marketAcceptText,true}, {marketReject,marketRejectText,true},
}

func marketFinanceAction(s string) gomokuCommand {
 for _, op := range marketFinanceOps {
  args, ok := strings.CutPrefix(s, op.text)
  if !ok { continue }
  if args != "" && !op.params { continue }
  c := gomokuCommand{kind:op.kind,game:marketChess,args:strings.TrimSpace(args)}
  return c
 }
 return gomokuCommand{}
}

func marketPositive(s string) (int, bool) {
 n, err := strconv.ParseUint(s,10,31)
 return int(n),err==nil && n>0
}

func marketPlotNumber(s string) (int, bool) {
 n, ok := marketPositive(s)
 if !ok || n > len(marketTiles) { return 0,false }
 return n-1,marketTiles[n-1].cost>0
}

func marketPlotLabel(pos int) string {
 return fmt.Sprintf("%02d 号「%s」",pos+1,marketTiles[pos].name)
}

func (b *marketBoard) plotValue(pos int) int {
 value := marketTiles[pos].cost
 for _, cost := range b.housePaid[pos][:b.houseLevel[pos]] { value+=int(cost) }
 return value
}

func (b *marketBoard) regionComplete(pos int, side gomokuStone) bool {
 start := pos / marketSideSteps * marketSideSteps
 for i:=start; i<start+marketSideSteps; i++ {
  if marketTiles[i].cost!=0 && (b.owner[i]!=side || b.mortgage[i]!=0) { return false }
 }
 return true
}

func (b *marketBoard) canMortgage(side gomokuStone, pos int) bool {
 return b.owner[pos]==side && b.mortgage[pos]==0
}

func (b *marketBoard) hasMortgageable(side gomokuStone) bool {
 for i := range b.owner { if b.canMortgage(side,i) { return true } }
 return false
}

func (b *marketBoard) nextBid(turn gomokuStone) int {
 if b.bidder!=0 {return b.bid+marketBidStep}
 return marketTiles[b.player[turn].pos].cost/2
}

func (t *gomokuTable) marketPhaseClock(now time.Time, duration time.Duration) {
 t.deadline=now.Add(duration)
 t.marketAutoAt=time.Time{}
 t.warned=1 // Do not repeat the initial 60-second rescue prompt.
 t.pushBoardURL=""
}

func (t *gomokuTable) marketNotice(text string, board bool) gomokuNotice {
 t.market.last=text
 if board { t.pushBoardURL="" }
 n:=t.notice(text)
 n.showBoard=board
 return n
}

func (e *gomokuEngine) marketStartAuction(key gomokuKey, r *gomokuRoom, now time.Time, text string) gomokuNotice {
 t:=r.table
 if !t.market.housesEnabled {return e.marketNext(key,r,now,text)}
 t.market.offer=false
 t.market.phase=marketAuction
 t.marketPhaseClock(now,marketAuctionTime)
 return t.marketNotice(text+"无主地开始公开拍卖。",true)
}

func (e *gomokuEngine) marketCloseAuction(key gomokuKey, r *gomokuRoom, now time.Time) gomokuNotice {
 t:=r.table; b:=&t.market
 if b.bidder==0 {return e.marketNext(key,r,now,"拍卖结束，无人出价，地块仍无主。")}
 // Other cash-changing actions are blocked during an auction.
 pos:=b.player[t.turn].pos
 b.player[b.bidder].cash-=b.bid
 b.owner[pos]=b.bidder
 return e.marketNext(key,r,now,fmt.Sprintf("拍卖成交！%s花 %d 银两拍下%s。",marketSide(b.bidder),b.bid,marketPlotLabel(pos)))
}

func (e *gomokuEngine) marketPayRent(key gomokuKey, r *gomokuRoom, now time.Time, text string, rent int) gomokuNotice {
 t:=r.table; b:=&t.market; side:=t.turn; p:=&b.player[side]
 owner:=b.owner[p.pos]
 if rent==0 {return e.marketNext(key,r,now,text+"这块地已抵押，不用付租。")}
 paid:=min(p.cash,rent)
 p.cash-=paid
 b.player[owner].cash+=paid
 if paid==rent {
  return e.marketNext(key,r,now,text+fmt.Sprintf("向%s付租 %d 银两。",marketSide(owner),rent))
 }
 p.auto=false
 p.out=1
 for i:=1;i<=b.count;i++ {if i!=int(side) && b.player[i].out!=0 {p.out++}}
 for i,holder:=range b.owner {
  if holder!=side {continue}
  b.owner[i],b.houseLevel[i],b.mortgage[i]=0,0,0
  b.housePaid[i]=[marketMaxHouseLevel]uint16{}
 }
 return e.marketNext(key,r,now,text+fmt.Sprintf("无力向%s付租（应付 %d，实付 %d），破产出局，名下地块收回为无主地。",marketSide(owner),rent,paid))
}

// Called after the sender's real ID is resolved to an active seat. It never
// performs IO or extends the current auction, rescue, trade or turn clock.
func (e *gomokuEngine) handleMarketFinance(key gomokuKey, r *gomokuRoom, now time.Time, side gomokuStone, c gomokuCommand, fail func(string) gomokuNotice) gomokuNotice {
 t:=r.table; b:=&t.market; p:=&b.player[side]
 if !b.housesEnabled {return fail("这项操作仅用于高级大富翁。")}
 switch b.phase {
 case marketAuction:
  if c.kind!=marketBid {return fail("正在拍卖，请等待拍卖结束。")}
  if side==t.turn {return fail("踩到这块地的玩家不能参加本场拍卖。")}
  amount,ok:=marketPositive(c.args)
  if !ok || amount<b.nextBid(t.turn) {return fail(fmt.Sprintf("最低出价 %d 银两。示例：%s %d。",b.nextBid(t.turn),marketBidText,b.nextBid(t.turn)))}
  if amount>p.cash {return fail("现金不足，不能出这个价。")}
  b.bid,b.bidder=amount,side
  return t.marketNotice(fmt.Sprintf("%s出价 %d 银两，目前领先。",marketSide(side),amount),false)
 case marketRentRescue:
  if side!=t.turn || c.kind!=marketMortgage && c.kind!=marketGiveUp { return fail("正在处理租金，只有欠租玩家能抵押或放弃救急。") }
  if c.kind==marketGiveUp {return e.marketPayRent(key,r,now,"已放弃抵押救急。",b.pendingRent)}
 }
 if c.kind==marketAccept || c.kind==marketReject {
  trade:=b.trade
  if trade.buyer!=side || !now.Before(trade.until) || (c.args!="" && c.args!=trade.token) {return fail("没有可由你处理的这笔报价，或报价已失效。")}
  if c.kind==marketReject {
   b.trade=marketTrade{}
   return t.marketNotice(marketSide(side)+"拒绝了地块报价。",false)
  }
  if p.cash<trade.price {return fail("现金不足，交易未成交。")}
  if b.owner[trade.pos]!=t.turn || b.mortgage[trade.pos]!=0 || b.offer {return fail("地块已不能交易。")}
  b.trade=marketTrade{}
  p.cash-=trade.price
  b.player[t.turn].cash+=trade.price
  b.owner[trade.pos]=side
  return t.marketNotice(fmt.Sprintf("交易成交！%s花 %d 银两买下%s，房屋一并转手。",marketSide(side),trade.price,marketPlotLabel(trade.pos)),true)
 }
 if side!=t.turn {return fail("只能在自己回合掷骰前操作。")}
 if b.phase==marketFree && (b.offer || p.auto) {return fail("请在手动回合掷骰前操作。")}
 if c.kind==marketSell {
  args:=strings.Fields(c.args)
  if len(args)!=3 {return fail("格式：大富翁出售 地块编号 买家号 价格，例如「大富翁出售 06 2 800」。")}
  if b.trade.buyer!=0 {return fail("已有一笔报价，等买家处理、到期或掷骰后再试。") }
  pos,plotOK:=marketPlotNumber(args[0]); buyer,buyerOK:=marketPositive(args[1]); price,priceOK:=marketPositive(args[2])
  if !plotOK || !b.canMortgage(side,pos) {return fail("只能出售自家未抵押地块。")}
  if !buyerOK || buyer>b.count || gomokuStone(buyer)==side || b.player[buyer].out!=0 {return fail("买家须是本局另一位尚未出局的玩家，填写他的玩家号。")}
  floor:=b.plotValue(pos)/2
  if !priceOK || price<floor {return fail(fmt.Sprintf("这块地的报价不能低于 %d 银两。",floor))}
  until:=now.Add(marketTradeTime)
  if t.deadline.Before(until) {until=t.deadline}
  b.trade=marketTrade{pos:pos,price:price,buyer:gomokuStone(buyer),until:until,token:gomokuNewLobbyID()}
  return t.marketNotice(fmt.Sprintf("%s向%s报价出售%s，连地带房。",marketSide(side),marketSide(gomokuStone(buyer)),marketPlotLabel(pos)),false)
 }
 if c.kind!=marketMortgage && c.kind!=marketRedeem && c.kind!=marketDemolish {return fail("当前不能进行这项操作。")}
 pos,ok:=marketPlotNumber(c.args)
 if !ok || b.owner[pos]!=side {return fail("请输入自家地块编号，可发「查看大富翁」核对。")}
 if b.trade.buyer!=0 && b.trade.pos==pos {return fail("这块地正在报价，报价结束后才能更改。")}
 label:=marketPlotLabel(pos)
 switch c.kind {
 case marketMortgage:
  if !b.canMortgage(side,pos) {return fail("这块地已经抵押。")}
  amount:=b.plotValue(pos)/2
  b.mortgage[pos]=amount
  p.cash+=amount
  text:=fmt.Sprintf("%s抵押%s，获得 %d 银两。",marketSide(side),label,amount)
  if b.phase==marketRentRescue {
   if p.cash>=b.pendingRent {return e.marketPayRent(key,r,now,text,b.pendingRent)}
   if !b.hasMortgageable(side) {return e.marketPayRent(key,r,now,text+"已无地可押。",b.pendingRent)}
  }
  return t.marketNotice(text,true)
 case marketRedeem:
  amount:=b.mortgage[pos]
  if amount==0 {return fail("这块地没有抵押。")}
  if p.cash<amount {return fail(fmt.Sprintf("赎回需 %d 银两，现金不足。",amount))}
  p.cash-=amount
  b.mortgage[pos]=0
  return t.marketNotice(fmt.Sprintf("%s花 %d 银两赎回%s，恢复收租。",marketSide(side),amount,label),true)
 default:
  level:=b.houseLevel[pos]
  if b.mortgage[pos]!=0 || level==0 {return fail("只能拆除自家未抵押地块上已有的房屋。")}
  refund:=int(b.housePaid[pos][level-1])/2
  p.cash+=refund
  b.housePaid[pos][level-1]=0
  b.houseLevel[pos]--
  return t.marketNotice(fmt.Sprintf("%s拆除%s的一级房屋，退 %d 银两；现为 %d 级，租金 %d 银两。",marketSide(side),label,refund,b.houseLevel[pos],b.currentRent(pos)),true)
 }
}
