package main

import (
 "fmt"
 "strings"
 "time"
)

type boardSpec int

const (
 compactBoard boardSpec = 10
 largeBoard boardSpec = 15
)

var boardSpecs = [...]boardSpec{compactBoard, largeBoard}

func (s boardSpec) valid() bool { return s == compactBoard || s == largeBoard }
func (s boardSpec) contains(p gomokuPoint) bool { return extraBounds(p, int(s), int(s)) }
func (s boardSpec) coordinates() string { return fmt.Sprintf("A–%c、1–%d", 'A'+s-1, s) }
func (s boardSpec) mines() int { if s == compactBoard { return 12 }; return 28 }
func (s boardSpec) fleet() uint8 { if s == compactBoard { return 3 }; return 2 }
func (s boardSpec) safeCells() int { return int(s*s)-s.mines() }
func (s boardSpec) dimensions() string { return fmt.Sprintf("%d×%d", s, s) }
func (s boardSpec) label(game chessKind) string {
 if game == mineChess { return fmt.Sprintf("%s · %d 雷", s.dimensions(), s.mines()) }
 return fmt.Sprintf("%s · 每人 %d 架", s.dimensions(), s.fleet())
}
func (s boardSpec) command(game chessKind) string { return fmt.Sprintf("%s%d", game.words().create, s) }

func usesBoardSpec(game chessKind) bool { return game == mineChess || game == planeChess || game == numberBomb }

func parseBoardSpecCommand(text string) gomokuCommand {
 if c := bombParseRange(text); c.kind != gomokuUnknown { return c }
 for _, game := range [...]chessKind{mineChess, planeChess} {
  rest, ok := strings.CutPrefix(text, game.words().create)
  if !ok { continue }
  rest = strings.ToLower(strings.TrimSpace(rest))
  if game == mineChess {
   if mode := mineParseMode(rest); mode != mineNoMode { return gomokuCommand{kind:gomokuChooseMode, game:game, mineMode:mode} }
  }
  for _, spec := range boardSpecs {
   size := fmt.Sprint(spec)
   if rest == size || rest == size+"x"+size || rest == size+"*"+size || rest == spec.dimensions() {
    return gomokuCommand{kind:gomokuChooseSpec, game:game, boardSize:int(spec)}
   }
  }
 }
 return gomokuCommand{}
}

type boardSpecRequest struct {
 host, lobbyID string
 expires time.Time
 mineMode mineMode
}

// Called under the engine lock before allocating a signup table; mode selection
// shares the original selection deadline, and signup gets its own full deadline.
func (e *gomokuEngine) checkBoardSpec(key gomokuKey, user string, cmd *gomokuCommand, now time.Time, hasTable bool) (gomokuNotice, bool) {
 if !usesBoardSpec(key.game) { return gomokuNotice{}, false }
 p, ok := e.specRequests[key]
 if ok && !now.Before(p.expires) {
  delete(e.specRequests, key)
  ok = false
 }
 w := key.game.words()
 info := func(text string) (gomokuNotice, bool) { return gomokuNotice{game:key.game, text:text}, true }
 if hasTable {
  if cmd.kind == gomokuChooseSpec || cmd.kind == gomokuChooseMode { return info("本群已有一桌"+w.create+"，不能更改选项。发送「"+w.view+"」查看。") }
  return gomokuNotice{}, false
 }
 prompt := func() (gomokuNotice, bool) {
  n := gomokuNotice{game:key.game, stage:gomokuChoosingSpec, deadline:p.expires, lobbyID:p.lobbyID, text:"请发起人选择本局规格（选定后才开放挑战）："}
  n.players[gomokuBlack] = p.host
  switch key.game {
  case numberBomb:
   n.text = "请选择初始数字范围，选定后才开放报名。\n六档上限：10、100、1000、10000、100000、1000000。\n也可手动发送「数字炸弹1-100」等对应档位。"
   n.showBoard = true
  case mineChess:
   n.mine.mode = p.mineMode
   if p.mineMode == mineNoMode {
    n.text = "请发起人先选模式。\n双图模式：各翻自己的盘，按同轮踩雷或扫完安全格裁定。\n积分模式：两人共盘，翻开所有安全格后比得分。\n也可手动发送「扫雷双图」或「扫雷积分」。"
   } else {
    n.text = "已选「"+p.mineMode.label()+"」。请发起人再选棋盘大小，选完才开始报名。\n也可手动发送「扫雷10」或「扫雷15」。"
   }
  default:
   for _, s := range boardSpecs { n.text += "\n"+s.label(key.game)+"：发送「"+s.command(key.game)+"」。" }
  }
  return n, true
 }
 switch cmd.kind {
 case gomokuCreate:
  if ok && p.host != user { return info("已有发起人在选择规格，请等对方选定后再挑战。") }
  if !ok {
   p = boardSpecRequest{host:user, expires:now.Add(gomokuJoinTime), lobbyID:gomokuNewLobbyID()}
   if e.specRequests == nil { e.specRequests = make(map[gomokuKey]boardSpecRequest) }
   e.specRequests[key] = p
  }
  return prompt()
 case gomokuChooseMode, gomokuChooseSpec:
  if !ok { return info("当前没有待选棋局，或已超时。请先发送「"+w.create+"」。") }
  if user != p.host { return info("只有发起人可以选择本局选项。") }
  if cmd.kind == gomokuChooseMode {
   if key.game != mineChess || cmd.mineMode == mineNoMode { return prompt() }
   if p.mineMode == mineNoMode {
    p.mineMode, p.lobbyID = cmd.mineMode, gomokuNewLobbyID()
    e.specRequests[key] = p
   }
   return prompt()
  }
  if key.game == numberBomb {
   if !bombRangeValid(cmd.boardSize) { return prompt() }
  } else if !boardSpec(cmd.boardSize).valid() { return prompt() }
  if key.game == mineChess {
   if p.mineMode == mineNoMode { return prompt() }
   cmd.mineMode = p.mineMode
  }
 case gomokuJoin:
  if ok { return info("发起人还在选择选项，选定后才可挑战。") }
 case gomokuView:
  if ok { return prompt() }
 case gomokuCancel:
  if ok {
   if user != p.host { return info("只有发起人可以取消选局。") }
   delete(e.specRequests, key)
   return info("已取消选局，未开桌，不结算。")
  }
 }
 return gomokuNotice{}, false
}
