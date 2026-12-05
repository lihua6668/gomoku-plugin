package main

import (
	"context"
	"fmt"
	"sync"
	"time"

 "go.etcd.io/bbolt"
)

type chessKind uint8

const (
	freeGomoku chessKind = iota
	chineseChess
	jungleChess
	ticChess
	militaryChess
	westernChess
	flightChess
	weiqiChess
	drinkChallenge
	marketChess
	planeChess
	mineChess
 planeMatchChess
 numberBomb
)

var chessKinds = [...]chessKind{freeGomoku, chineseChess, jungleChess, ticChess, militaryChess, westernChess, flightChess, weiqiChess, drinkChallenge, marketChess, planeChess, mineChess, planeMatchChess, numberBomb}

type gomokuKey struct {
	robot, group string
	game chessKind
}

type gomokuCommandKind uint8

const (
	gomokuUnknown gomokuCommandKind = iota
	gomokuCreate
	gomokuJoin
	gomokuPlay
	gomokuView
	gomokuCancel
	gomokuResign
	gomokuHelp
	gomokuCheckPush
	gomokuYesterday
	militaryFlip
	westernDraw
	flightStart
	flightRoll
	flightMove
	flightResume
	weiqiPass
	weiqiMark
	weiqiConfirm
	weiqiResume
	gomokuToday
	marketStart
	marketRoll
	marketBuy
	marketSkip
	marketResume
	gomokuChooseSpec
	planeModel
	bombStart
	gomokuTodayDetail
	gomokuYesterdayDetail
	gomokuChooseMode
	marketMenu
	marketMortgage
	marketRedeem
	marketDemolish
	marketGiveUp
	marketBid
	marketSell
	marketAccept
	marketReject
)

type gomokuCommand struct {
	kind gomokuCommandKind
	game chessKind
	from, pos gomokuPoint
	valid bool
	shared bool // resolve 走 / 认输 under the room lock
	args string
	promotion byte
	boardSize int
	mineMode mineMode
	marketAdvanced bool
	lobbyID, nickname string
}

type gomokuStage uint8

const (
	gomokuNeutral gomokuStage = iota
	gomokuWaiting
	gomokuPlaying
	gomokuFinished
	gomokuOccupied // another game holds the group's exclusive in-progress slot
	gomokuDeploy
	gomokuChoosingSpec
)

// Notices and board snapshots are values, independent of the mutable table.
type gomokuNotice struct {
	game chessKind
	stage gomokuStage
	text string
	brand string // title snapshot for a single reply and its rendered image
	players, avatars [bombMaxPlayers + 1]string
	next, winner gomokuStone
	board gomokuBoard
	xiangqi xiangqiBoard
	jungle jungleBoard
	tic ticBoard
	military militaryBoard
	western westernBoard
	flight flightBoard
	weiqi weiqiBoard
	drink drinkPublic
	market marketBoard
	plane planePublic
	mine mineNotice
	bomb bombPublic
	planeInvite bool
 matchHost string
 matchPhase planeMatchPhase
 matchMode string
 matchSeconds int
 matchPrepareReminder bool
	marketQuietRoster bool // During active reminders, ping only the intended recipient.
	marketBadges [5]marketBadge
	sideBadges [3]marketBadge
	showBoard, signupRules bool
	deadline, at, startedAt time.Time
	lobbyID string
	nicknames [bombMaxPlayers + 1]string
	departed [bombMaxPlayers + 1]bool
	signupReminder, signupCanJoin bool
	signupStart string
}

type gomokuTable struct {
	game chessKind
	players, avatars [bombMaxPlayers + 1]string
	nicknames [bombMaxPlayers + 1]string
	departed [bombMaxPlayers + 1]bool
	lobbyID string
	turn gomokuStone
	board gomokuBoard
	xiangqi xiangqiBoard
	jungle jungleBoard
	tic ticBoard
	military militaryBoard
	western westernBoard
	flight flightBoard
	weiqi weiqiBoard
	westernHistory map[westernPosition]int
	weiqiHistory map[weiqiCells]struct{}
	drink drinkTable
	plane planeGame
 match planeMatchState
	mine mineTable
	bomb bombTable
	market marketBoard
	marketBadges [5]marketBadge
	sideBadges [3]marketBadge
	marketAutoAt, marketPushAt time.Time
	flightAutoAt, flightPushAt time.Time
	repetitions map[xiangqiPosition]uint8
	jungleRepetitions map[junglePosition]uint8
	deadline, idleAt, startedAt time.Time
	warned, signupWarned uint8 // counts of thresholds consumed for the current turn and signup
	pushAuth gomokuPushAuth
	pushBoardURL string
	pushBoardBrand string
	pushCtx context.Context
	pushCancel context.CancelFunc
}

// These fields are only accessed while holding the engine mutex.
func (t *gomokuTable) pendingPushContext() context.Context {
	if t.pushCtx == nil { t.pushCtx, t.pushCancel = context.WithCancel(context.Background()) }
	return t.pushCtx
}

func (t *gomokuTable) stopPendingPush() {
	if t.pushCancel != nil { t.pushCancel() }
	t.pushCtx, t.pushCancel = nil, nil
}

func (t *gomokuTable) running() bool { return t.turn != gomokuEmpty }

func (t *gomokuTable) notice(text string) gomokuNotice {
	n := gomokuNotice{game:t.game, stage:gomokuWaiting, text:text, players:t.players, avatars:t.avatars, deadline:t.deadline, startedAt:t.startedAt, lobbyID:t.lobbyID, nicknames:t.nicknames, departed:t.departed}
	n.flight, n.weiqi = t.flight, t.weiqi
	if t.running() {
		n.tic, n.military, n.western = t.tic, t.military.public(), t.western
		n.stage, n.next, n.board, n.xiangqi, n.jungle, n.showBoard = gomokuPlaying, t.turn, t.board, t.xiangqi, t.jungle, true
	}
	if t.game == mineChess { n.mine, n.sideBadges = t.mine.snapshot(false), t.sideBadges }
	if t.game == numberBomb { n.bomb, n.showBoard = t.bomb.bombPublic, true }
	if t.game == drinkChallenge { n.drink, n.showBoard = t.drink.public(), true }
	if t.game == marketChess { n.market, n.marketBadges, n.showBoard = t.market, t.marketBadges, true }
	if isPlaneGame(t.game) {
		n.plane, n.sideBadges = t.plane.public, t.sideBadges
		if t.plane.deploying { n.stage, n.next, n.showBoard = gomokuDeploy, gomokuEmpty, false }
	}
 if t.game==planeMatchChess {
  n.matchHost,n.matchPhase,n.matchMode,n.matchSeconds=t.match.host,t.match.phase,t.match.mode,t.match.seconds
  if t.match.phase<matchSignup {n.stage=gomokuChoosingSpec}
 }
	return n
}

func (t *gomokuTable) resetTurnClock(now time.Time) {
 duration:=gomokuTurnTime
 if t.game==planeMatchChess && t.match.seconds>0 {duration=time.Duration(t.match.seconds)*time.Second}
	t.deadline, t.idleAt = now.Add(duration), now.Add(gomokuIdleTime)
	t.warned = 0
 if t.game==planeMatchChess && duration==60*time.Second {t.warned=1} // No reminder at the instant the turn starts.
	t.pushBoardURL = ""
}

type gomokuRoom struct {
	table *gomokuTable
	latest gomokuNotice
}

type gomokuEngine struct {
	mu sync.Mutex
	rooms map[gomokuKey]*gomokuRoom
	specRequests map[gomokuKey]boardSpecRequest
	stop, done chan struct{}
	audit *gomokuAudit
	push *gomokuPushWorker
	stats *gomokuStatsStore
	access *gomokuGroupAccess
 planeDB *bbolt.DB
 planeDrafts map[planeDraftKey]planeDraft
 activeSaves, badSaves map[gomokuKey]bool
 nextSaveClock time.Time
 pushRefreshAt map[string]time.Time
 resumeFailed bool
 tableChange *gomokuTableChange
}

var gomoku gomokuEngine

const gomokuRecentTime = 30 * time.Minute

func (r *gomokuRoom) finish(now time.Time, text string, winner gomokuStone) gomokuNotice {
	n := r.table.notice(text)
	n.stage, n.next, n.winner, n.at = gomokuFinished, gomokuEmpty, winner, now
 if n.game==planeMatchChess && winner==gomokuEmpty{n.showBoard=false}
	n.deadline = time.Time{}
	r.table.stopPendingPush()
	r.table, r.latest = nil, n
	return n
}

// Only real game outcomes call settle. Replaying a notice never writes stats.
func (e *gomokuEngine) settle(key gomokuKey, r *gomokuRoom, now time.Time, text string, winner gomokuStone) gomokuNotice {
	var answer [3]planeGrid
	reveal := isPlaneGame(r.table.game) && r.table.running() && !r.table.plane.deploying && winner != gomokuEmpty
	if reveal {
		for s := gomokuBlack; s <= gomokuWhite; s++ { answer[s] = r.table.plane.fleet[s].cells }
	}
	if key.game == numberBomb {
		r.table.bomb.answer, r.table.bomb.loser = r.table.bomb.secret, r.table.turn
	}
	t := r.table
	n := r.finish(now, text, winner)
	if n.game == mineChess && t.mine.mode == mineDual {
		n.mine = t.mine.snapshot(true)
		r.latest = n
	}
	if reveal {
		n.plane.answer = answer
		n.plane.revealed = true
		r.latest = n
	}
	// All live mutations, including timeout settlements, run inside changeTables.
	e.tableChange.rounds = append(e.tableChange.rounds, n)
	return n
}

func gomokuNoticeHasPlayer(n gomokuNotice, user string) bool {
	for _, id := range n.players[1:] { if id != "" && id == user { return true } }
	return false
}

func (r *gomokuRoom) recent(now time.Time) gomokuNotice {
	if r.latest.at.IsZero() || !now.Before(r.latest.at.Add(gomokuRecentTime)) { return gomokuNotice{} }
	return r.latest
}

func (e *gomokuEngine) handle(key gomokuKey, user string, cmd gomokuCommand) (result gomokuNotice) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.groupPushContext(key)==nil{return gomokuNotice{game:key.game}}
	if !e.changeTables(key,func(){result=e.handleLocked(key,user,cmd)}){
		return gomokuNotice{game:key.game,text:gomokuSaveErrorText}
	}
	return
}

func (e *gomokuEngine) handleLocked(key gomokuKey, user string, cmd gomokuCommand) (result gomokuNotice) {
	now := time.Now()
 if key.game==planeChess && cmd.kind==gomokuPlay {
  candidate:=key;candidate.game=planeMatchChess
  if r:=e.rooms[candidate];r!=nil && r.table!=nil && r.table.running() { return e.handleMatchLocked(candidate,user,"比赛翻",cmd,now,gomokuPushAuth{}) }
 }
	if cmd.kind == militaryFlip {
		mineKey := key
		mineKey.game = mineChess
		if room := e.rooms[mineKey]; room != nil && room.table != nil {
			key, cmd = mineKey, gomokuParseMove(mineChess, cmd.args)
		}
	}
	if cmd.shared {
		for _, kind := range chessKinds {
			if kind == flightChess || kind == drinkChallenge || kind == marketChess || kind == numberBomb || isPlaneGame(kind) || (cmd.kind == gomokuPlay && kind.words().play != cmd.game.words().play) { continue }
			candidate := key
			candidate.game = kind
			if room := e.rooms[candidate]; room != nil && room.table != nil { key = candidate; break }
		}
		if cmd.kind == gomokuPlay { cmd = gomokuParseMove(key.game, cmd.args) }
	}
	game := key.game
	words := game.words()
	info := func(s string) gomokuNotice { return gomokuNotice{game:game, text:s} }
	if e.rooms == nil { return info("棋局插件尚未启用。") }
	r := e.rooms[key]
	if r != nil {
		wasDrinking := game == drinkChallenge && r.table != nil && r.table.running()
		e.advance(key, r, now)
		// A drink submitted at the deadline reports the result instead of reopening a table.
		if wasDrinking && r.table == nil && cmd.kind == gomokuCreate && gomokuNoticeHasPlayer(r.latest, user) {
			return r.latest
		}
	}
	if !e.lobbyMatches(key, cmd.lobbyID) { return gomokuLobbyStale(game) }
	if (r == nil || r.table == nil) && (cmd.kind == gomokuCreate || cmd.kind == gomokuChooseSpec || cmd.kind == gomokuChooseMode || cmd.kind == gomokuJoin) {
		if n, occupied := e.occupiedByOther(key, now); occupied { return n }
	}
	if n, handled := e.checkBoardSpec(key, user, &cmd, now, r != nil && r.table != nil); handled { return n }
	if r == nil || r.table == nil {
		if r != nil && (cmd.kind == gomokuView || cmd.kind == gomokuPlay || cmd.kind == gomokuResign || cmd.kind == gomokuJoin || cmd.kind == flightRoll || cmd.kind == flightMove || cmd.kind == flightResume || cmd.kind == flightStart || cmd.kind == bombStart || isMarketAction(cmd.kind)) {
			if n := r.recent(now); n.text != "" && (cmd.kind == gomokuView || !n.showBoard || gomokuNoticeHasPlayer(n, user)) {
				n.text = "最近一桌：" + n.text
				return n
			}
		}
		if cmd.kind != gomokuCreate && cmd.kind != gomokuChooseSpec {
			if game == marketChess {
				return info("本群当前没有大富翁桌。发送「大富翁」选择玩法。")
			}
			return info("本群当前没有" + words.create + "桌。发送「" + words.create + "」开桌。")
		}
		if r == nil {
			r = &gomokuRoom{}
			e.rooms[key] = r
		}
		if game == jungleChess && !jungleLoadArt().ready { return info("走兽棋的棋子图片尚未齐全，暂不能开桌。") }
		t := &gomokuTable{game:game, deadline:now.Add(gomokuJoinTime), lobbyID:gomokuNewLobbyID()}
		t.players[gomokuBlack], t.nicknames[gomokuBlack] = user, cmd.nickname
		if game == weiqiChess {
			size := cmd.boardSize
			if size != 9 && size != 13 { size = 19 }
			t.weiqi = weiqiBoard{size:size,last:-1}
		}
		if usesBoardSpec(game) {
			spec := boardSpec(cmd.boardSize)
			if game == numberBomb {
				t.bomb.bombPublic = bombPublic{limit:cmd.boardSize, low:1, high:cmd.boardSize, count:1}
			} else if game == mineChess {
				t.mine = mineTable{spec: spec, mode: cmd.mineMode}
				for i := range t.mine.boards { t.mine.boards[i].spec = spec }
			} else {
				t.plane.public.spec = spec
				t.plane.fleet[gomokuBlack].spec, t.plane.fleet[gomokuWhite].spec = spec, spec
			}
			delete(e.specRequests, key)
		}
		r.table = t
		if game == numberBomb { return t.notice("数字机关已设好，点击「报名」入席。") }
		if game == drinkChallenge { return t.notice("月上檐角，酒已温好，静候来客。") }
		if game == marketChess {
			t.market = marketBoard{count: 1, housesEnabled: cmd.marketAdvanced}
			return t.notice("崇仁坊招募商家，点击「加入」或发送「加入大富翁」入席。")
		}
		if game == flightChess { t.flight.count = 1; return t.notice("飞行棋已开桌。满 4 人自动开局；2–3 人时房主可手动开局。每人 3 架飞机，掷到 5 或 6 可起飞，只有 6 可再掷。") }
		text := "已开桌。另一位群友发送「" + words.join + "」即可开打。"
		if game == planeChess { text = "云海棋桌已开。另一位群友点「挑战」或发「加入飞机头」。" }
		if game == mineChess { text = "石庭雷盘已开。另一位群友点「挑战」或发「加入扫雷」。" }
		n := t.notice(text)
		n.signupRules = true
		return n
	}
	t := r.table
	wasRunning := t.running()
	defer func() {
		if r.table != t { return }
		if cmd.kind == gomokuJoin && !wasRunning {
			for i := 1; i < len(t.players); i++ {
				if t.players[i] == user && cmd.nickname != "" { t.nicknames[i] = cmd.nickname }
			}
		}
		if !wasRunning && t.running() { e.claimGroup(key, t, now, &result) }
	}()
	if game == drinkChallenge { return e.handleDrink(key, r, now, user, cmd) }
	if game == flightChess { return e.handleFlight(key, r, now, user, cmd) }
	if game == marketChess { return e.handleMarket(key, r, now, user, cmd) }
	if game == numberBomb { return e.handleBomb(key, r, now, user, cmd) }
	if game == planeChess { return e.handlePlane(key, r, now, user, cmd) }
	switch cmd.kind {
	case gomokuCreate:
		if t.running() { return info("本群已有进行中的" + words.create + "。发送「" + words.view + "」观战。") }
		return t.notice("本群已有一桌正在报名。")
	case gomokuJoin:
		if user == t.players[gomokuBlack] || user == t.players[gomokuWhite] { return info("你已在这桌，不能重复报名。") }
		if t.running() { return info("这桌已经开局。发送「" + words.view + "」观战。") }
		t.players[gomokuWhite], t.turn = user, gomokuBlack
		switch game {
		case weiqiChess:
			t.weiqiHistory = map[weiqiCells]struct{}{t.weiqi.cells:{}}
		case militaryChess:
			t.military = militaryInitial()
		case westernChess:
			t.western = westernInitial()
			t.westernHistory = map[westernPosition]int{t.western.position(t.turn):1}
		case chineseChess:
			t.xiangqi = xiangqiInitialBoard()
			t.repetitions = map[xiangqiPosition]uint8{{cells:t.xiangqi.cells, turn:t.turn}: 1}
		case jungleChess:
			t.jungle = jungleInitialBoard()
			t.jungleRepetitions = map[junglePosition]uint8{{cells:t.jungle.cells, turn:t.turn}: 1}
		}
		t.resetTurnClock(now)
		if game == militaryChess { return t.notice("开局！房主先翻棋，第一枚翻出的棋决定双方阵营。") }
		if game == mineChess {
			if t.mine.mode == mineDual { return t.notice("开局！黑方（房主）先翻上图，白方翻下图。各自首翻安全，每人每轮只翻一次。可发送「扫雷翻D5」翻自己的盘。") }
			return t.notice("开局！两人共用一张棋盘，全局首翻安全。可发送「" + words.example + "」翻格。")
		}
		return t.notice("开局！房主执" + game.sideName(t.turn) + "先行。可发送「" + words.example + "」" + words.moveName + "。")
	case gomokuView:
		if !t.running() { return t.notice("尚未开局，正在等待第二位玩家。") }
		return t.notice("当前盘面")
	case gomokuCancel:
		if t.running() { return info("已开局，不能取消。玩家可以发送「" + words.resign + "」。") }
		if user != t.players[gomokuBlack] { return info("只有房主可以取消报名。") }
		return r.finish(now, "房主已取消报名，不结算。", gomokuEmpty)
	case gomokuPlay, gomokuResign, militaryFlip, westernDraw, weiqiPass, weiqiMark, weiqiConfirm, weiqiResume:
		if !t.running() { return info("还在报名，第二位玩家加入后才能下棋。") }
		var side gomokuStone
		if t.players[gomokuBlack] == user { side = gomokuBlack }
		if t.players[gomokuWhite] == user { side = gomokuWhite }
		if side == gomokuEmpty { return info("只有本局玩家可以下棋或认输。") }
		if cmd.kind == gomokuResign { return e.settle(key, r, now, game.sideName(side)+"方认输。", side.other()) }
		if game == weiqiChess { return e.handleWeiqi(key,r,now,side,cmd) }
		if cmd.kind == westernDraw { return e.claimWesternDraw(key, r, now, side, cmd) }
		if side != t.turn { return info("还没轮到你。发送「" + words.view + "」可看当前回合。") }
		if !cmd.valid {
			if game == mineChess { return info(mineCoordHelp(t.mine.spec)) }
			return info(words.coordHelp)
		}
		switch game {
		case chineseChess: return e.playXiangqi(key, r, now, cmd.from, cmd.pos)
		case jungleChess: return e.playJungle(key, r, now, cmd.from, cmd.pos)
		case mineChess: return e.playMine(key, r, now, cmd.pos)
		case ticChess: return e.playTic(key, r, now, cmd.pos)
		case militaryChess: return e.playMilitary(key, r, now, cmd)
		case westernChess: return e.playWestern(key, r, now, cmd)
		}
		p := cmd.pos
		if !p.valid() { return info(words.coordHelp) }
		if t.board.cells[p.y][p.x] != gomokuEmpty { return info("该位置已有棋子，请选一个空位。") }
		t.board.cells[p.y][p.x] = side
		t.board.moves++
		t.board.last = p
		moveText := fmt.Sprintf("第 %d 手：%s方下在 %s。", t.board.moves, game.sideName(side), p)
		if t.board.fiveFrom(p) { return e.settle(key, r, now, moveText+"连成五子，赢得本局！", side) }
		if t.board.moves == gomokuSize*gomokuSize { return e.settle(key, r, now, moveText+"棋盘已满，和棋，不结算。", gomokuEmpty) }
		t.turn = side.other()
		t.resetTurnClock(now)
		return t.notice(moveText)
	}
	return info("发送「" + words.help + "」查看指令。")
}

func (e *gomokuEngine) playXiangqi(key gomokuKey, r *gomokuRoom, now time.Time, from, to gomokuPoint) gomokuNotice {
	t := r.table
	b, side := &t.xiangqi, t.turn
	if !b.cells.legal(from, to, side) {
		return gomokuNotice{game:chineseChess, text:"这一步不合法：请检查棋子走法，且走后己方不能被将军、将帅不能照面。"}
	}
	piece, target := b.cells[from.y][from.x], b.cells[to.y][to.x]
	b.cells[to.y][to.x], b.cells[from.y][from.x] = piece, xiangqiPiece{}
	b.moves++
	b.from, b.to = from, to
	text := fmt.Sprintf("第 %d 手：%s方%s %s → %s", b.moves, chineseChess.sideName(side), piece.name(), from, to)
	if target.role != xiangqiNone {
		text += "，吃掉" + target.name()
		clear(t.repetitions) // captures are irreversible: earlier positions cannot reappear
	}
	text += "。"
	next := side.other()
	check := b.cells.inCheck(next)
	if !b.cells.hasMove(next) {
		if check { return e.settle(key, r, now, text+"将死！", side) }
		return e.settle(key, r, now, text+"对方无合法走法，困毙！", side)
	}
	position := xiangqiPosition{cells:b.cells, turn:next}
	t.repetitions[position]++
	if t.repetitions[position] >= 3 { return e.settle(key, r, now, text+"同一盘面且同一方走累计出现三次，和棋，不结算。", gomokuEmpty) }
	if check { text += "将军！" }
	t.turn = next
	t.resetTurnClock(now)
	return t.notice(text)
}
