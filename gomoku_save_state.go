package main

import (
 "maps"
 "time"
)

// Durable V1 board fields. Keep gameplay's private structs out of gob's wire
// format (it ignores unexported fields). Never persist a notice, credential,
// URL, context or push queue. A version change needs an explicit migration.
type savedPoint struct{ X,Y int }
func savePoint(p gomokuPoint) savedPoint {return savedPoint{p.x,p.y}}
func(p savedPoint) point() gomokuPoint {return gomokuPoint{p.X,p.Y}}

type savedGomoku struct{ Cells [gomokuSize][gomokuSize]gomokuStone; Moves int; Last savedPoint }
type savedXiangqiPiece struct{ Role xiangqiRole; Side gomokuStone }
type savedXiangqiCells [xiangqiRows][xiangqiCols]savedXiangqiPiece
type savedXiangqi struct{ Cells savedXiangqiCells; Moves int; From,To savedPoint }
type savedXiangqiPos struct{ Cells savedXiangqiCells; Turn gomokuStone }
func saveXiangqi(c xiangqiCells)(v savedXiangqiCells){
 for y,row:=range c{for x,p:=range row{v[y][x]=savedXiangqiPiece{p.role,p.side}}};return
}
func(v savedXiangqiCells) cells()(c xiangqiCells){
 for y,row:=range v{for x,p:=range row{c[y][x]=xiangqiPiece{p.Role,p.Side}}};return
}
type savedJunglePiece struct{ Side gomokuStone; Role jungleRole }
type savedJungleCells [jungleRows][jungleCols]savedJunglePiece
type savedJungle struct{ Cells savedJungleCells; Moves int; From,To savedPoint }
type savedJunglePos struct{ Cells savedJungleCells; Turn gomokuStone }
func saveJungle(c jungleCells)(v savedJungleCells){
 for y,row:=range c{for x,p:=range row{v[y][x]=savedJunglePiece{p.side,p.role}}};return
}
func(v savedJungleCells) cells()(c jungleCells){
 for y,row:=range v{for x,p:=range row{c[y][x]=junglePiece{p.Side,p.Role}}};return
}
type savedTic struct{ Cells [3][3]gomokuStone; Last savedPoint; Moves int }
type savedMilitaryPiece struct{ Role int; Color gomokuStone; Open bool }
type savedMilitary struct{ Cells [militaryRows][militaryCols]savedMilitaryPiece; FirstColor gomokuStone; Last savedPoint; Moves int }
type savedWestern struct{ Cells [64]int8; Castle uint8; EP,Half,Last,Moves int }
type savedWesternPos struct{ Cells [64]int8; Castle uint8; EP int; Side gomokuStone }
type savedWeiqi struct{ Cells weiqiCells; Dead [weiqiMax*weiqiMax]bool; Confirmed [3]bool; Size,Moves,Passes,Last int; Scoring bool }
type savedFlight struct{ Count,Dice,LastDice,Ranks int; Planes [5][flightPlaneCount]int; Rank [5]int; Auto [5]bool }
type savedMarketPlayer struct{ Pos,Cash,Out,Rank int; Auto bool }
// Older gob snapshots may omit mode selection and construction fields.
type savedMarket struct {
 Count, Round, Dice int
 Player [5]savedMarketPlayer
 Owner [len(marketTiles)]gomokuStone
 HouseLevel [len(marketTiles)]uint8
 HousePaid [len(marketTiles)][marketMaxHouseLevel]uint16
 Mortgage [len(marketTiles)]int
 Phase marketPhase
 PendingRent, Bid int
 Bidder gomokuStone
 Trade *savedMarketTrade
 HousesEnabled bool
 ModeSelected bool
 Offer bool
 Last string
}
type savedMarketTrade struct{ Pos,Price int; Buyer gomokuStone; Until time.Time; Token string }
type savedDrink struct{ Cups,PoisonCup int }
type savedBomb struct{ Limit,Low,High,Count,Last,Moves int; LastSide gomokuStone; Secret int }
type savedMineBoard struct{ Spec boardSpec; Cells [largeBoard][largeBoard]uint8; Scores [3]int; Opened,Hits,Moves int; Last savedPoint; Mines mineLayout }
type savedMine struct{ Spec boardSpec; Mode mineMode; Boards [2]savedMineBoard }
type savedFleet struct{ Spec boardSpec; Cells planeGrid; Count,Limit uint8; Pieces [3]planePiece }
type savedPlane struct{ Fleet [3]savedFleet; Spec boardSpec; Guesses [3]planeGrid; Count,Down [3]uint8; Last savedPoint; LastTarget gomokuStone; Moves int; Limit uint8; Match,Deploying bool }
type savedMatch struct{ Host string; Phase planeMatchPhase; Seconds int; Mode string; PrepareWarned uint8 }
type savedSpec struct{ Host,LobbyID string; Expires time.Time; MineMode mineMode }

type savedTable struct {
 Game chessKind
 Players,Nicknames [bombMaxPlayers+1]string
 Departed [bombMaxPlayers+1]bool
 LobbyID string
 Turn gomokuStone
 Deadline,IdleAt,StartedAt time.Time
 MarketAutoAt,MarketPushAt,FlightAutoAt,FlightPushAt time.Time
 Warned,SignupWarned uint8
 Gomoku *savedGomoku
 Xiangqi *savedXiangqi
 XiangqiHistory map[savedXiangqiPos]uint8
 Jungle *savedJungle
 JungleHistory map[savedJunglePos]uint8
 Tic *savedTic
 Military *savedMilitary
 Western *savedWestern
 WesternHistory map[savedWesternPos]int
 Weiqi *savedWeiqi
 WeiqiHistory map[weiqiCells]struct{}
 Flight *savedFlight
 Market *savedMarket
 Drink *savedDrink
 Bomb *savedBomb
 Mine *savedMine
 Plane *savedPlane
 Match *savedMatch
}

func saveTable(t *gomokuTable) savedTable {
 v:=savedTable{Game:t.game,Players:t.players,Nicknames:t.nicknames,Departed:t.departed,LobbyID:t.lobbyID,Turn:t.turn,
  Deadline:t.deadline,IdleAt:t.idleAt,StartedAt:t.startedAt,MarketAutoAt:t.marketAutoAt,MarketPushAt:t.marketPushAt,FlightAutoAt:t.flightAutoAt,FlightPushAt:t.flightPushAt,Warned:t.warned,SignupWarned:t.signupWarned}
 switch t.game {
 case freeGomoku:
  b:=t.board;v.Gomoku=&savedGomoku{b.cells,b.moves,savePoint(b.last)}
 case chineseChess:
  b:=t.xiangqi;v.Xiangqi=&savedXiangqi{saveXiangqi(b.cells),b.moves,savePoint(b.from),savePoint(b.to)}
  v.XiangqiHistory=make(map[savedXiangqiPos]uint8,len(t.repetitions));for p,n:=range t.repetitions{v.XiangqiHistory[savedXiangqiPos{saveXiangqi(p.cells),p.turn}]=n}
 case jungleChess:
  b:=t.jungle;v.Jungle=&savedJungle{saveJungle(b.cells),b.moves,savePoint(b.from),savePoint(b.to)}
  v.JungleHistory=make(map[savedJunglePos]uint8,len(t.jungleRepetitions));for p,n:=range t.jungleRepetitions{v.JungleHistory[savedJunglePos{saveJungle(p.cells),p.turn}]=n}
 case ticChess:
  b:=t.tic;v.Tic=&savedTic{b.cells,savePoint(b.last),b.moves}
 case militaryChess:
  b:=t.military;v.Military=&savedMilitary{FirstColor:b.firstColor,Last:savePoint(b.last),Moves:b.moves}
  for y,row:=range b.cells{for x,p:=range row{v.Military.Cells[y][x]=savedMilitaryPiece{p.role,p.color,p.open}}}
 case westernChess:
  b:=t.western;v.Western=&savedWestern{b.cells,b.castle,b.ep,b.half,b.last,b.moves}
  v.WesternHistory=make(map[savedWesternPos]int,len(t.westernHistory));for p,n:=range t.westernHistory{v.WesternHistory[savedWesternPos{p.cells,p.castle,p.ep,p.side}]=n}
 case weiqiChess:
  b:=t.weiqi;v.Weiqi=&savedWeiqi{b.cells,b.dead,b.confirmed,b.size,b.moves,b.passes,b.last,b.scoring};v.WeiqiHistory=t.weiqiHistory
 case flightChess:
  b:=t.flight;v.Flight=&savedFlight{b.count,b.dice,b.lastDice,b.ranks,b.planes,b.rank,b.auto}
 case marketChess:
  b := &t.market
  v.Market = &savedMarket{Count:b.count, Round:b.round, Dice:b.dice, Owner:b.owner, HouseLevel:b.houseLevel, HousePaid:b.housePaid, Mortgage:b.mortgage, Phase:b.phase, PendingRent:b.pendingRent, Bid:b.bid, Bidder:b.bidder, HousesEnabled:b.housesEnabled, ModeSelected:true, Offer:b.offer, Last:b.last}
  if q:=b.trade;q.buyer!=0 {v.Market.Trade=&savedMarketTrade{Pos:q.pos,Price:q.price,Buyer:q.buyer,Until:q.until,Token:q.token}}
  for i,p:=range b.player{v.Market.Player[i]=savedMarketPlayer{p.pos,p.cash,p.out,p.rank,p.auto}}
 case drinkChallenge:
  v.Drink=&savedDrink{t.drink.cups,t.drink.poisonCup}
 case numberBomb:
  b:=t.bomb;v.Bomb=&savedBomb{b.limit,b.low,b.high,b.count,b.last,b.moves,b.lastSide,b.secret}
 case mineChess:
  v.Mine=&savedMine{Spec:t.mine.spec,Mode:t.mine.mode}
  for i,b:=range t.mine.boards{v.Mine.Boards[i]=savedMineBoard{b.spec,b.cells,b.scores,b.opened,b.hits,b.moves,savePoint(b.last),b.mines}}
 case planeChess,planeMatchChess:
  b:=t.plane.public;v.Plane=&savedPlane{Spec:b.spec,Guesses:b.guesses,Count:b.count,Down:b.down,Last:savePoint(b.last),LastTarget:b.lastTarget,Moves:b.moves,Limit:b.limit,Match:b.match,Deploying:t.plane.deploying}
  for i,p:=range t.plane.fleet{v.Plane.Fleet[i]=savedFleet{p.spec,p.cells,p.count,p.limit,p.pieces}}
  if t.game==planeMatchChess{m:=t.match;v.Match=&savedMatch{m.host,m.phase,m.seconds,m.mode,m.prepareWarned}}
 }
 return v
}

func(v savedTable) table() *gomokuTable {
 t:=&gomokuTable{game:v.Game,players:v.Players,nicknames:v.Nicknames,departed:v.Departed,lobbyID:v.LobbyID,turn:v.Turn,
  deadline:v.Deadline,idleAt:v.IdleAt,startedAt:v.StartedAt,marketAutoAt:v.MarketAutoAt,marketPushAt:v.MarketPushAt,flightAutoAt:v.FlightAutoAt,flightPushAt:v.FlightPushAt,warned:v.Warned,signupWarned:v.SignupWarned}
 limit:=2
 if t.lobbyID=="" || t.warned>3 || t.signupWarned>3{return nil}
 switch t.game{
 case freeGomoku:
  b:=v.Gomoku;if b==nil{return nil};t.board=gomokuBoard{cells:b.Cells,moves:b.Moves,last:b.Last.point()}
 case chineseChess:
  b:=v.Xiangqi;if b==nil{return nil};t.xiangqi=xiangqiBoard{cells:b.Cells.cells(),moves:b.Moves,from:b.From.point(),to:b.To.point()}
  t.repetitions=make(map[xiangqiPosition]uint8,len(v.XiangqiHistory));for p,n:=range v.XiangqiHistory{t.repetitions[xiangqiPosition{cells:p.Cells.cells(),turn:p.Turn}]=n}
 case jungleChess:
  b:=v.Jungle;if b==nil{return nil};t.jungle=jungleBoard{cells:b.Cells.cells(),moves:b.Moves,from:b.From.point(),to:b.To.point()}
  t.jungleRepetitions=make(map[junglePosition]uint8,len(v.JungleHistory));for p,n:=range v.JungleHistory{t.jungleRepetitions[junglePosition{cells:p.Cells.cells(),turn:p.Turn}]=n}
 case ticChess:
  b:=v.Tic;if b==nil{return nil};t.tic=ticBoard{cells:b.Cells,last:b.Last.point(),moves:b.Moves}
 case militaryChess:
  b:=v.Military;if b==nil{return nil};t.military=militaryBoard{firstColor:b.FirstColor,last:b.Last.point(),moves:b.Moves}
  for y,row:=range b.Cells{for x,p:=range row{t.military.cells[y][x]=militaryPiece{p.Role,p.Color,p.Open}}}
 case westernChess:
  b:=v.Western;if b==nil{return nil};t.western=westernBoard{b.Cells,b.Castle,b.EP,b.Half,b.Last,b.Moves}
  t.westernHistory=make(map[westernPosition]int,len(v.WesternHistory));for p,n:=range v.WesternHistory{t.westernHistory[westernPosition{p.Cells,p.Castle,p.EP,p.Side}]=n}
 case weiqiChess:
  b:=v.Weiqi;if b==nil || b.Size!=9&&b.Size!=13&&b.Size!=19{return nil};t.weiqi=weiqiBoard{b.Cells,b.Dead,b.Confirmed,b.Size,b.Moves,b.Passes,b.Last,b.Scoring}
  t.weiqiHistory=v.WeiqiHistory;if t.weiqiHistory==nil{t.weiqiHistory=make(map[weiqiCells]struct{})}
 case flightChess:
  b:=v.Flight;if b==nil || b.Count<1 || b.Count>4{return nil};limit=b.Count;t.flight=flightBoard{b.Count,b.Dice,b.LastDice,b.Ranks,b.Planes,b.Rank,b.Auto}
 case marketChess:
  b := v.Market
  if b == nil || b.Count < 1 || b.Count > 4 {
   return nil
  }
  limit = b.Count
  if !b.restore(t) {return nil}
 case drinkChallenge:
  b:=v.Drink;if b==nil || t.running()&&(b.PoisonCup<1||b.PoisonCup>drinkCupCount||b.Cups<0||b.Cups>=b.PoisonCup){return nil};t.drink=drinkTable{cups:b.Cups,poisonCup:b.PoisonCup}
 case numberBomb:
  b:=v.Bomb;if b==nil||!bombRangeValid(b.Limit)||b.Count<1||b.Count>bombMaxPlayers||b.Low<1||b.High>b.Limit||b.Low>b.High||t.running()&&(b.Secret<b.Low||b.Secret>b.High){return nil}
  limit=b.Count;t.bomb=bombTable{bombPublic:bombPublic{limit:b.Limit,low:b.Low,high:b.High,count:b.Count,last:b.Last,moves:b.Moves,lastSide:b.LastSide},secret:b.Secret}
 case mineChess:
  b:=v.Mine;if b==nil||!b.Spec.valid()||b.Mode!=mineDual&&b.Mode!=minePoints{return nil};t.mine=mineTable{spec:b.Spec,mode:b.Mode}
  for i,p:=range b.Boards{if p.Spec!=b.Spec{return nil};t.mine.boards[i]=mineGame{minePublic:minePublic{p.Spec,p.Cells,p.Scores,p.Opened,p.Hits,p.Moves,p.Last.point()},mines:p.Mines}}
 case planeChess,planeMatchChess:
  b:=v.Plane;if b==nil||b.Match!=(t.game==planeMatchChess){return nil}
  wantSpec:=true
  if t.game==planeMatchChess{
   m:=v.Match;if m==nil||m.Host==""||!gomokuValidOwnerID(m.Host)||m.Phase<matchPickSpec||m.Phase>matchPlay||m.PrepareWarned>3{return nil}
   if (m.Phase>=matchPrepare)!=t.running() || (m.Phase==matchPrepare)!=b.Deploying{return nil}
   if m.Phase>=matchPickMode && m.Seconds!=60 && m.Seconds!=100 && m.Seconds!=200 && m.Seconds!=300{return nil}
   wantSpec=m.Phase!=matchPickSpec
   if wantSpec && (b.Limit<2||b.Limit>3){return nil}
   t.match=planeMatchState{m.Host,m.Phase,m.Seconds,m.Mode,m.PrepareWarned}
  }
  if wantSpec && !b.Spec.valid(){return nil}
  t.plane=planeGame{public:planePublic{spec:b.Spec,guesses:b.Guesses,count:b.Count,down:b.Down,last:b.Last.point(),lastTarget:b.LastTarget,moves:b.Moves,limit:b.Limit,match:b.Match},deploying:b.Deploying}
  for i,p:=range b.Fleet{
   if i>0 && (p.Spec!=b.Spec||p.Count>3||p.Count!=b.Count[i]){return nil}
   t.plane.fleet[i]=planePlacement{p.Spec,p.Cells,p.Count,p.Limit,p.Pieces}
  }
 default:return nil
 }
 if int(t.turn)>limit || t.running()&&(limit<2||t.players[2]==""||t.players[t.turn]==""||t.startedAt.IsZero()){return nil}
 if t.players[1]=="" && t.game!=planeMatchChess{return nil}
 if !t.running() && t.deadline.IsZero(){return nil}
 sized:=t.game==flightChess||t.game==marketChess||t.game==numberBomb
 for i,id:=range t.players{
  if id==""{if i>0&&i<=limit&&(sized||t.running()){return nil};continue}
  if i<1||i>limit||!gomokuSafeFragment(id){return nil}
  for _,p:=range t.players[:i]{if p==id{return nil}}
 }
 return t
}

// Cheap deep copy for rollback; the histories are the only reference-valued
// game data. Transient push state is not serialized.
func(t *gomokuTable) clone() *gomokuTable {
 if t==nil{return nil};c:=*t
 c.repetitions=maps.Clone(t.repetitions);c.jungleRepetitions=maps.Clone(t.jungleRepetitions)
 c.westernHistory=maps.Clone(t.westernHistory);c.weiqiHistory=maps.Clone(t.weiqiHistory)
 return &c
}
