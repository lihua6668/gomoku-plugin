package main

import (
 "crypto/rand"
 "fmt"
 "strings"
 "time"
)

const gomokuLobbyHelp = "不同玩法可同时报名；第一桌开局后自动取消本群其他待选和报名桌。报名有空位时，剩 60／40／20 秒尝试提醒。"

// The engine mutex covers the whole start transition, including dismissal of other lobbies.
func (e *gomokuEngine) occupiedByOther(key gomokuKey, now time.Time) (gomokuNotice, bool) {
 for _, game := range chessKinds {
  if game == key.game { continue }
  k := key; k.game = game
  r := e.rooms[k]
  if r == nil || r.table == nil || !r.table.running() { continue }
  e.advance(k, r, now)
  t := r.table
  if t == nil || !t.running() { continue }
  state := "进行中"
  if t.weiqi.scoring { state = "正在数子" }
  if t.plane.deploying {
   state = "正在布阵"
   if t.match.mode == "主持" { state = "正在配题" }
  }
  w := game.words()
  n := gomokuNotice{game: game, stage: gomokuOccupied}
  name := w.create
  if game == marketChess {
   n.market.housesEnabled = t.market.housesEnabled
   name = marketModeName(n.market.housesEnabled)
  }
  n.text = "本群已有一桌「" + name + "」" + state + "，开局期间不能另开桌。发送「" + w.view + "」查看。"
  return n, true
 }
 return gomokuNotice{}, false
}

func (e *gomokuEngine) claimGroup(key gomokuKey, t *gomokuTable, now time.Time, n *gomokuNotice) {
 t.startedAt = now // The first start includes private setup for plane games.
 t.stopPendingPush() // Also invalidate enqueued reminders for the winning lobby.
 t.lobbyID = gomokuNewLobbyID() // Retire all pre-start controls, even for the winning lobby.
 n.lobbyID = t.lobbyID
 var cancelled []string
 for _, game := range chessKinds {
  if game == key.game { continue }
  k := key; k.game = game
  removed := false
  name := game.words().create
  if p, ok := e.specRequests[k]; ok {
   delete(e.specRequests, k)
   removed = now.Before(p.expires)
  }
  if r := e.rooms[k]; r != nil && r.table != nil && !r.table.running() {
   removed = removed || now.Before(r.table.deadline)
   if game == marketChess { name = marketModeName(r.table.market.housesEnabled) }
   r.table.stopPendingPush()
   r.table = nil // Preserve any previous completed result, without settling this table.
   if r.latest.at.IsZero() { delete(e.rooms,k) }
  }
  if removed { cancelled = append(cancelled, name) }
 }
 if len(cancelled)>0 { n.text += "\n本桌已开始，已自动取消本群其他待选或报名桌："+strings.Join(cancelled,"、")+"。不结算。" }
}

func (t *gomokuTable) signupOpen() bool {
 if t.running() { return false }
 switch t.game {
 case planeMatchChess: return t.match.phase == matchSignup && t.players[2] == ""
 case flightChess: return t.flight.count < 4
 case marketChess: return t.market.count < 4
 case numberBomb: return t.bomb.count < bombMaxPlayers
 default: return t.players[2] == ""
 }
}

func (t *gomokuTable) newSignupReminder(start string, canStart bool) gomokuNotice {
 text := ""
 if t.signupOpen() {
  text = "报名提醒：还有空位，点击下方「报名」或发送「"+t.game.words().join+"」。"
  if t.game==mineChess { text = t.mine.mode.label()+" · "+t.mine.spec.label(mineChess)+"\n"+text }
 }
 if canStart {
  if text != "" { text += "\n" }
  role := "房主"
  if t.game==planeMatchChess { role = "主持人" }
  text += "开局提醒：请"+role+"点击或发送「"+start+"」。未开局到时自动解散。"
 }
 n := t.notice(text)
 n.signupReminder = true
 n.signupCanJoin = t.signupOpen()
 if canStart { n.signupStart = start }
 n.showBoard = false
 return n
}

// Rebuild the reminder if the lobby filled or became startable while queued.
func (e *gomokuEngine) signupReminderNotice(p *gomokuPushWorker, job gomokuPushJob) (gomokuNotice, bool) {
 e.mu.Lock()
 defer e.mu.Unlock()
 r := e.rooms[job.key]
 if e.push != p || r == nil || r.table == nil { return gomokuNotice{}, false }
 t := r.table
 if t.lobbyID != job.notice.lobbyID || !t.deadline.Equal(job.notice.deadline) { return gomokuNotice{}, false }
 start, canStart := t.signupStartCommand()
 if !canStart && !t.signupOpen() { return gomokuNotice{}, false }
 return t.newSignupReminder(start, canStart), true
}

func gomokuSignupText(n gomokuNotice, at func(string)string) string {
 if n.signupStart == "" { return n.text }
 id := n.players[1]
 if n.game == planeMatchChess { id = n.matchHost }
 if m := at(id); m != "" { return n.text+"\n"+m }
 return n.text
}

// The nonce ties a pre-game control to the original lobby, even across restarts.
// Manual (unqualified) commands still act on the current lobby.
const gomokuLobbySeparator = " |桌:"

func gomokuNewLobbyID() string { return rand.Text() }

func gomokuSplitLobbyCommand(text string) (string, string) {
 base, id, ok := strings.Cut(text, gomokuLobbySeparator)
 if !ok || len(id) != 26 { return text, "" }
 for _, c := range id { if !(c >= 'A' && c <= 'Z' || c >= '2' && c <= '7') { return text, "" } }
 return strings.TrimSpace(base), id
}

func (n gomokuNotice) lobbyCommand(data string) string {
 if n.lobbyID == "" { return data }
 w := n.game.words()
 if n.stage == gomokuDeploy && data == w.cancel { return data + gomokuLobbySeparator + n.lobbyID }
 if n.stage != gomokuChoosingSpec && n.stage != gomokuWaiting { return data }
 if data == w.join || data == w.cancel || data == flightStartText || data == marketStartText || data == bombStartText || data == matchStart || strings.HasPrefix(data, matchSpec) || strings.HasPrefix(data, matchClock) || strings.HasPrefix(data, matchMode) || (usesBoardSpec(n.game) && parseBoardSpecCommand(data).kind != gomokuUnknown) {
  return data + gomokuLobbySeparator + n.lobbyID
 }
 return data
}

func (e *gomokuEngine) lobbyMatches(key gomokuKey, id string) bool {
 if id == "" { return true }
 if r := e.rooms[key]; r != nil && r.table != nil { return (!r.table.running() || r.table.plane.deploying) && r.table.lobbyID == id }
 return e.specRequests[key].lobbyID == id
}

func gomokuLobbyStale(game chessKind) gomokuNotice {
 return gomokuNotice{game:game, text:fmt.Sprintf("这个按钮对应的桌已取消、超时或开局。请发送「%s」查看当前状态。",game.words().view)}
}
