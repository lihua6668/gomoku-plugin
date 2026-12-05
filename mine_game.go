package main

import (
 "fmt"
 "math/rand/v2"
 "strings"
 "time"
)

const minePenalty = 3

var mineWords = chessWords{"扫雷", "加入扫雷", "扫雷翻", "查看扫雷", "取消扫雷", "扫雷认输", "扫雷帮助", "翻 D5", "翻5d", "翻格", "请输入翻格坐标。"}

type mineMode uint8

const (
 mineNoMode mineMode = iota
 mineDual
 minePoints
)

var mineModes = [...]mineMode{mineDual, minePoints}

func (m mineMode) label() string {
 switch m {
 case mineDual: return "双图模式"
 case minePoints: return "积分模式"
 default: return ""
 }
}

func (m mineMode) command() string { return mineWords.create + m.label() }

func mineParseMode(rest string) mineMode {
 rest = strings.TrimSpace(rest)
 for _, mode := range mineModes {
  if rest == mode.label() || rest == strings.TrimSuffix(mode.label(), "模式") { return mode }
 }
 return mineNoMode
}

func mineCoordHelp(s boardSpec) string {
 return "本局坐标为 "+s.coordinates()+"，例如「翻D5」「翻5d」或「扫雷翻D5」。"
}

// Zero is hidden, 1–9 represent revealed counts 0–8, 10 is a hit, and 11 is an unhit mine shown only in the final dual-board snapshot.
const (
 mineHit uint8 = 10
 mineFinal uint8 = 11
)

type mineLayout [largeBoard][largeBoard]bool

type minePublic struct {
 spec boardSpec
 cells [largeBoard][largeBoard]uint8
 scores [3]int
 opened, hits, moves int
 last gomokuPoint
}

type mineGame struct {
 minePublic
 mines mineLayout
}

type mineTable struct {
 spec boardSpec
 mode mineMode
 boards [2]mineGame // dual: black, then white; points: shared at index 0
}

type mineNotice struct {
 spec boardSpec
 mode mineMode
 boards [2]minePublic
}

func (t *mineTable) snapshot(reveal bool) mineNotice {
 n := mineNotice{spec:t.spec, mode:t.mode}
 for i,b := range t.boards {
  n.boards[i] = b.minePublic
  if reveal && t.mode == mineDual {
   for y,row := range b.mines {
    for x,hasMine := range row {
     if hasMine && n.boards[i].cells[y][x] == 0 { n.boards[i].cells[y][x] = mineFinal }
    }
   }
  }
 }
 return n
}

func (b *mineGame) seed(first gomokuPoint, differentFrom *mineLayout) {
 // Uniform sample without replacement; exclude the first flip and, for white, black's layout.
 size := int(b.spec)
 skip := first.y*size + first.x
 for {
  var layout mineLayout
  order := rand.Perm(size*size-1)
  for _, idx := range order[:b.spec.mines()] {
   if idx >= skip { idx++ }
   layout[idx/size][idx%size] = true
  }
  if differentFrom == nil || layout != *differentFrom { b.mines = layout; return }
 }
}

func mineNeighbors(size int, p gomokuPoint, visit func(gomokuPoint)) {
 for y:=max(0,p.y-1); y<=min(size-1,p.y+1); y++ {
  for x:=max(0,p.x-1); x<=min(size-1,p.x+1); x++ {
   if x!=p.x || y!=p.y { visit(gomokuPoint{x,y}) }
  }
 }
}

func (b *mineGame) reveal(first gomokuPoint, side gomokuStone, differentFrom *mineLayout) (diff int) {
 if b.moves==0 { b.seed(first,differentFrom) }
 b.moves++
 b.last=first
 if b.mines[first.y][first.x] {
  b.cells[first.y][first.x]=mineHit
  b.hits++
  b.scores[side]-=minePenalty
  return -minePenalty
 }
 size := int(b.spec)
 var visit func(gomokuPoint)
 visit=func(p gomokuPoint) {
  if b.cells[p.y][p.x]!=0 || b.mines[p.y][p.x] {return}
  mark:=uint8(1)
  mineNeighbors(size,p,func(q gomokuPoint){if b.mines[q.y][q.x] {mark++}})
  b.cells[p.y][p.x]=mark
  diff++
  if mark==1 { mineNeighbors(size,p,visit) }
 }
 visit(first)
 b.opened+=diff
 b.scores[side]+=diff
 return diff
}

func (e *gomokuEngine) playMine(key gomokuKey,r *gomokuRoom,now time.Time,p gomokuPoint)gomokuNotice {
 t:=r.table
 m,side:=&t.mine,t.turn
 if !m.spec.contains(p) {return gomokuNotice{game:mineChess,text:mineCoordHelp(m.spec)}}
 b:=&m.boards[0]
 var differentFrom *mineLayout
 if m.mode==mineDual && side==gomokuWhite { b=&m.boards[1]; differentFrom=&m.boards[0].mines }
 if b.cells[p.y][p.x]!=0 { return gomokuNotice{game:mineChess,text:"这个格子已翻开，请选择未翻的格子。"} }
 diff:=b.reveal(p,side,differentFrom)
 var text string
 if m.mode==mineDual {
  var done bool
  var winner gomokuStone
  text, winner, done = m.dualResult(side,p,diff)
  if done { return e.settle(key,r,now,text,winner) }
 } else {
  text=fmt.Sprintf("第 %d 手：%s翻开 %s，",b.moves,side.name(),p)
  if diff<0 {text+=fmt.Sprintf("踩雷扣 %d 分，不出局。",-diff)} else {text+=fmt.Sprintf("翻开 %d 个安全格，得 %d 分。",diff,diff)}
  if b.opened==m.spec.safeCells() {
   winner:=gomokuEmpty
   text+="全部安全格已翻开，"
   switch {
   case b.scores[gomokuBlack]>b.scores[gomokuWhite]: winner=gomokuBlack
   case b.scores[gomokuWhite]>b.scores[gomokuBlack]: winner=gomokuWhite
   }
   if winner==gomokuEmpty {text+="同分和局，双方 0 zxb。"} else {text+=winner.name()+"积分领先，赢得本局！"}
   return e.settle(key,r,now,text,winner)
  }
 }
 t.turn=side.other()
 t.resetTurnClock(now)
 return t.notice(text)
}

// After black's flip always allow white to complete the round. Only a completed round
// compares hits or cleared boards; forfeits are handled by the common clock/resign path.
func (m *mineTable) dualResult(side gomokuStone,p gomokuPoint,diff int) (string,gomokuStone,bool) {
 a,b:=&m.boards[0],&m.boards[1]
 safe:=m.spec.safeCells()
 text:=fmt.Sprintf("第 %d 轮：%s翻开自己的 %s，",a.moves,side.name(),p)
 if diff<0 { text+="踩雷！" } else { text+=fmt.Sprintf("翻开 %d 个安全格。",diff) }
 if side==gomokuBlack {
  switch {
  case a.hits>0: text+="后手还可翻完本轮，若同样踩雷则和局。"
  case a.opened==safe: text+="先手已扫完安全格，等后手翻完本轮再结算。"
  }
  return text,gomokuEmpty,false
 }
 switch {
 case a.hits>0 && b.hits>0: return text+"双方同轮踩雷，和局，双方 0 zxb。",gomokuEmpty,true
 case a.hits>0: return text+"本轮只有黑方踩雷，黑方负。",gomokuWhite,true
 case b.hits>0: return text+"本轮只有白方踩雷，白方负。",gomokuBlack,true
 case a.opened==safe && b.opened==safe: return text+"双方同轮扫完安全格，和局，双方 0 zxb。",gomokuEmpty,true
 case a.opened==safe: return text+"黑方率先扫完安全格，获胜！",gomokuBlack,true
 case b.opened==safe: return text+"白方率先扫完安全格，获胜！",gomokuWhite,true
 default: return text,gomokuEmpty,false
 }
}

func mineHelp(f func(string,bool)string, markdown bool)string {
 w:=mineWords
 return f(w.create,false)+" 发起后，房主在 3 分钟内先选 "+f(mineDual.command(),false)+" 或 "+f(minePoints.command(),false)+"，再选 "+f(compactBoard.command(mineChess),false)+"（"+compactBoard.label(mineChess)+"）或 "+f(largeBoard.command(mineChess),false)+"（"+largeBoard.label(mineChess)+"）。选完才报名，另一位点「挑战」或发 "+f(w.join,false)+" 即开局，房主先翻。\n"+
 "双图模式：两人各翻自己的盘，雷位不同，各自首翻安全。每人翻一次为一轮；先手踩雷后仍由后手完成本轮，单人踩雷判负，两人同轮踩雷判和。两人都没踩雷时，先扫完安全格胜、同轮扫完和。\n"+
 fmt.Sprintf("积分模式：双方共盘，全局首翻安全。新翻安全格每个 +1 分，踩雷 −%d 分但不出局；翻完安全格后高分胜，同分和。两种模式的空白格都会自动展开。\n",minePenalty)+
 mineLegend(markdown)+"\n"+
 "用 "+f(w.example,true)+" 或 "+f(w.alternateExample,true)+" 翻格；10×10："+compactBoard.coordinates()+"；15×15："+largeBoard.coordinates()+"。空格可省、字母不分大小写、数字字母可互换。\n"+
 "用 "+f(w.view,false)+" 查看；开局前房主可 "+f(w.cancel,false)+"，开局后玩家可 "+f(w.resign,false)+"。\n"+
 chessClockHelp+"\n"+chessPayout+"；和局双方 0 zxb。\n"+gomokuStatsHelp(f)
}
