package main

func (v *savedMarket) restore(t *gomokuTable) bool {
 if int(t.turn)>v.Count || v.Round<0 || v.Round>marketRounds || v.Dice<0 || v.Dice>6 || t.deadline.IsZero() || t.running()!=(v.Round>0) {return false}
 // Unlabeled waiting tables used the v68 construction rules. Older running
 // tables already have their actual mode, cash and house levels in the save.
 advanced:=v.HousesEnabled || !v.ModeSelected && !t.running()
 b:=marketBoard{count:v.Count,round:v.Round,dice:v.Dice,owner:v.Owner,houseLevel:v.HouseLevel,housePaid:v.HousePaid,mortgage:v.Mortgage,phase:v.Phase,pendingRent:v.PendingRent,bid:v.Bid,bidder:v.Bidder,housesEnabled:advanced,offer:v.Offer,last:v.Last}
 for i,p:=range v.Player {
  if p.Pos<0 || p.Pos>=len(marketTiles) || p.Cash<0 || p.Out<0 || p.Out>=v.Count || p.Rank!=0 || p.Out!=0 && (p.Auto || p.Cash!=0) {return false}
  b.player[i]=marketPlayer{p.Pos,p.Cash,p.Out,p.Rank,p.Auto}
 }
 for i, side:=range b.owner {
  level,principal,price:=b.houseLevel[i],b.mortgage[i],marketTiles[i].cost
  if int(side)>v.Count || level>marketMaxHouseLevel || principal<0 {return false}
  if side!=0 && (!t.running() || price==0 || b.player[side].out!=0) {return false}
  if (level!=0 || principal!=0) && (!advanced || side==0) {return false}
  for j,paid:=range b.housePaid[i] {
   if j>=int(level) {if paid!=0 {return false};continue}
   base:=price*(j+1)
   if paid==0 {b.housePaid[i][j]=uint16(base)} else if int(paid)!=base && int(paid)!=base*4/5 {return false}
  }
  if principal!=0 && principal!=b.plotValue(i)/2 {return false}
 }
 p:=b.player[t.turn]
 if p.out!=0 || b.offer && (!t.running() || p.auto || b.owner[p.pos]!=0 || marketTiles[p.pos].cost==0 || p.cash<marketTiles[p.pos].cost) {return false}
 if b.phase!=marketFree && (!t.running() || !advanced || b.offer || v.Trade!=nil) {return false}
 if b.phase!=marketAuction && (b.bid!=0 || b.bidder!=0) {return false}
 if b.phase!=marketRentRescue && b.pendingRent!=0 {return false}
 switch b.phase {
 case marketFree:
 case marketRentRescue:
  owner:=b.owner[p.pos]
  if owner==0 || owner==t.turn || b.pendingRent!=b.currentRent(p.pos) || b.pendingRent<=p.cash || !b.hasMortgageable(t.turn) {return false}
 case marketAuction:
  cost:=marketTiles[p.pos].cost
  if b.owner[p.pos]!=0 || cost==0 || p.auto || int(b.bidder)>v.Count || b.bidder==t.turn {return false}
  if b.bidder==0 {if b.bid!=0{return false}} else if b.bid<cost/2 || b.player[b.bidder].out!=0 || b.player[b.bidder].cash<b.bid {return false}
 default:return false
 }
 if q:=v.Trade;q!=nil {
  if !t.running() || !advanced || b.offer || p.auto || q.Buyer==0 || int(q.Buyer)>v.Count || q.Buyer==t.turn || b.player[q.Buyer].out!=0 {return false}
  if q.Pos<0 || q.Pos>=len(marketTiles) || !b.canMortgage(t.turn,q.Pos) || q.Price<b.plotValue(q.Pos)/2 || !marketTradeToken(q.Token) {return false}
  if q.Until.IsZero() || q.Until.After(t.deadline) {return false}
  b.trade=marketTrade{pos:q.Pos,price:q.Price,buyer:q.Buyer,until:q.Until,token:q.Token}
 }
 t.market=b
 return true
}

func marketTradeToken(s string) bool {
 if len(s)!=26 {return false}
 for _,c:=range s {if !(c>='A' && c<='Z' || c>='2' && c<='7') {return false}}
 return true
}
