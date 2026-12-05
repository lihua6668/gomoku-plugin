package main

import (
 "fmt"
 "time"
)

const jungleCols, jungleRows = 7, 9

type jungleRole uint8
const (
 jungleNone jungleRole = iota
 jungleRat
 jungleCat
 jungleDog
 jungleWolf
 jungleLeopard
 jungleTiger
 jungleLion
 jungleElephant
)

func (r jungleRole) name() string {
 return [...]string{"", "鼠", "猫", "狗", "狼", "豹", "虎", "狮", "象"}[r]
}

type junglePiece struct { side gomokuStone; role jungleRole }
type jungleCells [jungleRows][jungleCols]junglePiece
type jungleBoard struct { cells jungleCells; moves int; from, to gomokuPoint }
type junglePosition struct { cells jungleCells; turn gomokuStone }

func jungleInBounds(p gomokuPoint) bool { return p.x >= 0 && p.x < jungleCols && p.y >= 0 && p.y < jungleRows }
func jungleWater(p gomokuPoint) bool { return p.y >= 3 && p.y <= 5 && (p.x == 1 || p.x == 2 || p.x == 4 || p.x == 5) }
func jungleDen(p gomokuPoint) gomokuStone {
 if p.x == 3 && p.y == 0 { return gomokuBlack }
 if p.x == 3 && p.y == jungleRows-1 { return gomokuWhite }
 return gomokuEmpty
}
func jungleTrap(p gomokuPoint) gomokuStone {
 switch p {
 case gomokuPoint{2,0}, gomokuPoint{4,0}, gomokuPoint{3,1}: return gomokuBlack
 case gomokuPoint{2,8}, gomokuPoint{4,8}, gomokuPoint{3,7}: return gomokuWhite
 }
 return gomokuEmpty
}

func jungleInitialBoard() jungleBoard {
 var b jungleBoard
 for _, p := range [...]struct { x,y int; role jungleRole }{
  {0,0,jungleLion}, {6,0,jungleTiger}, {1,1,jungleDog}, {5,1,jungleCat}, {0,2,jungleRat}, {2,2,jungleLeopard}, {4,2,jungleWolf}, {6,2,jungleElephant},
 } {
  b.cells[p.y][p.x] = junglePiece{gomokuBlack,p.role}
  b.cells[jungleRows-1-p.y][jungleCols-1-p.x] = junglePiece{gomokuWhite,p.role}
 }
 return b
}

func (b *jungleCells) legal(from, to gomokuPoint, side gomokuStone) bool {
 if side == gomokuEmpty || from == to || !jungleInBounds(from) || !jungleInBounds(to) || jungleDen(to) == side { return false }
 if from.x != to.x && from.y != to.y { return false }
 mover, target := b[from.y][from.x], b[to.y][to.x]
 if mover.side != side || target.side == side { return false }
 dx, dy := xiangqiSign(to.x-from.x), xiangqiSign(to.y-from.y)
 step := func(p gomokuPoint) gomokuPoint { return gomokuPoint{p.x+dx,p.y+dy} }
 next := step(from)
 if next != to {
  if (mover.role != jungleLion && mover.role != jungleTiger) || jungleWater(from) || !jungleWater(next) { return false }
  for jungleWater(next) {
   if b[next.y][next.x].role != jungleNone { return false }
   next = step(next)
  }
  if next != to { return false }
 }
 if jungleWater(to) && mover.role != jungleRat { return false }
 if target.role == jungleNone { return true }
 if jungleWater(from) != jungleWater(to) { return false }
 if jungleTrap(to) == side { return true }
 if mover.role == jungleElephant && target.role == jungleRat { return false }
 return mover.role >= target.role || (mover.role == jungleRat && target.role == jungleElephant)
}

func (b *jungleCells) hasPiece(side gomokuStone) bool {
 for _, row := range b { for _, p := range row { if p.side == side { return true } } }
 return false
}

func (b *jungleCells) hasMove(side gomokuStone) bool {
 for y, row := range b { for x, p := range row {
  if p.side != side { continue }
  from := gomokuPoint{x,y}
  for _, d := range [...]gomokuPoint{{1,0},{-1,0},{0,1},{0,-1}} {
   to := gomokuPoint{x+d.x,y+d.y}
   if b.legal(from,to,side) { return true }
   if (p.role == jungleLion || p.role == jungleTiger) && jungleWater(to) {
    for jungleWater(to) { to.x += d.x; to.y += d.y }
    if b.legal(from,to,side) { return true }
   }
  }
 } }
 return false
}

func (e *gomokuEngine) playJungle(key gomokuKey, r *gomokuRoom, now time.Time, from, to gomokuPoint) gomokuNotice {
 t := r.table
 b, side := &t.jungle, t.turn
 if !b.cells.legal(from,to,side) { return gomokuNotice{game:jungleChess,text:"这一步不合法，请检查棋子的走法、河道、陷阱和兽穴。"} }
 piece, target := b.cells[from.y][from.x], b.cells[to.y][to.x]
 b.cells[to.y][to.x], b.cells[from.y][from.x] = piece, junglePiece{}
 b.moves++
 b.from, b.to = from,to
 text := fmt.Sprintf("第 %d 手：%s方%s %s → %s", b.moves, jungleChess.sideName(side), piece.role.name(), from,to)
 if target.role != jungleNone { text += "，吃掉"+target.role.name(); clear(t.jungleRepetitions) }
 text += "。"
 next := side.other()
 if jungleDen(to) == next { return e.settle(key,r,now,text+"进入对方兽穴，赢得本局！",side) }
 if !b.cells.hasPiece(next) { return e.settle(key,r,now,text+"吃光对方棋子，赢得本局！",side) }
 if !b.cells.hasMove(next) { return e.settle(key,r,now,text+"对方无合法走法，判负。",side) }
 position := junglePosition{b.cells,next}
 t.jungleRepetitions[position]++
 if t.jungleRepetitions[position] >= 3 { return e.settle(key,r,now,text+"同一盘面且同一方走累计出现三次，和棋，不结算。",gomokuEmpty) }
 t.turn = next
 t.resetTurnClock(now)
 return t.notice(text)
}
