package main

import "time"

const gomokuBoardURLTTL = 2 * time.Minute

type gomokuBoardURLKey struct {
 room gomokuKey
 lobby string
 frame any
}

var gomokuBoardURLs gomokuCache[gomokuBoardURLKey,string]

// Match the inputs of gomokuWriteBoard, not the text of a reply. The cache is
// scoped to one robot/group/game/table. It never receives a private notice or
// a revealed plane answer. New renderers must opt in with their full inputs.
func gomokuBoardKey(key gomokuKey,n gomokuNotice)(v gomokuBoardURLKey,ok bool) {
 if !n.showBoard||key.robot==""||n.lobbyID==""||n.game!=key.game{return v,false}
 v.room,v.lobby=key,n.lobbyID
 switch n.game {
 case freeGomoku: v.frame=n.board
 case chineseChess: v.frame=n.xiangqi
 case jungleChess: v.frame=n.jungle
 case ticChess: v.frame=n.tic
 case militaryChess: v.frame=n.military
 case westernChess: v.frame=n.western
 case weiqiChess: v.frame=n.weiqi
 case drinkChallenge: v.frame=drinkPanelVariant(n)
 case flightChess: v.frame=struct{b flightBoard;s gomokuStone;title string}{n.flight,n.next,n.brand}
 case marketChess:
  // Bids, cash, quotes and clocks are text-only; reuse the identical image.
  b:=&n.market
  v.frame=struct{
   owner [len(marketTiles)]gomokuStone
   level [len(marketTiles)]uint8
   mortgage [len(marketTiles)]int
   pos [5]uint8
   count int
   playing, advanced bool
   next gomokuStone
   title string
  }{owner:b.owner,level:b.houseLevel,mortgage:b.mortgage,pos:marketVisiblePositions(b),count:b.count,playing:b.round!=0,advanced:b.housesEnabled,next:n.next,title:n.brand}
 case planeChess,planeMatchChess:
  if n.plane.revealed{return gomokuBoardURLKey{},false}
  v.frame=n.plane
 case mineChess:
  if n.stage==gomokuFinished{return gomokuBoardURLKey{},false}
  v.frame=struct{b mineNotice;stage gomokuStage}{n.mine,n.stage}
 default:
  // The number bomb image has a live seconds counter. Reuse only its background.
  return gomokuBoardURLKey{},false
 }
 return v,true
}
