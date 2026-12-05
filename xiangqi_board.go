package main

const (
	xiangqiCols = 9
	xiangqiRows = 10
	xiangqiRed = gomokuBlack // shared first-player slot
	xiangqiBlack = gomokuWhite
)

type xiangqiRole uint8

const (
	xiangqiNone xiangqiRole = iota
	xiangqiKing
	xiangqiAdvisor
	xiangqiElephant
	xiangqiHorse
	xiangqiRook
	xiangqiCannon
	xiangqiPawn
)

type xiangqiPiece struct {
	role xiangqiRole
	side gomokuStone
}

type xiangqiCells [xiangqiRows][xiangqiCols]xiangqiPiece

type xiangqiBoard struct {
	cells xiangqiCells
	moves int
	from, to gomokuPoint
}

type xiangqiPosition struct {
	cells xiangqiCells
	turn gomokuStone
}

func xiangqiInitialBoard() xiangqiBoard {
	var b xiangqiBoard
	back := [...]xiangqiRole{xiangqiRook, xiangqiHorse, xiangqiElephant, xiangqiAdvisor, xiangqiKing, xiangqiAdvisor, xiangqiElephant, xiangqiHorse, xiangqiRook}
	for x, role := range back {
		b.cells[0][x] = xiangqiPiece{role, xiangqiRed}
		b.cells[9][x] = xiangqiPiece{role, xiangqiBlack}
	}
	for _, x := range [...]int{1, 7} {
		b.cells[2][x] = xiangqiPiece{xiangqiCannon, xiangqiRed}
		b.cells[7][x] = xiangqiPiece{xiangqiCannon, xiangqiBlack}
	}
	for x := 0; x < xiangqiCols; x += 2 {
		b.cells[3][x] = xiangqiPiece{xiangqiPawn, xiangqiRed}
		b.cells[6][x] = xiangqiPiece{xiangqiPawn, xiangqiBlack}
	}
	return b
}

func xiangqiInBounds(p gomokuPoint) bool {
	return p.x >= 0 && p.x < xiangqiCols && p.y >= 0 && p.y < xiangqiRows
}

func xiangqiHome(y int, side gomokuStone) bool {
	if side == xiangqiRed { return y < 5 }
	return y >= 5
}

func xiangqiPalace(p gomokuPoint, side gomokuStone) bool {
	if p.x < 3 || p.x > 5 { return false }
	if side == xiangqiRed { return p.y <= 2 }
	return p.y >= 7
}

func xiangqiSign(n int) int {
	if n < 0 { return -1 }
	if n > 0 { return 1 }
	return 0
}

func xiangqiAbs(n int) int { return n * xiangqiSign(n) }

// screens counts pieces strictly between two distinct points on an orthogonal line.
func (b *xiangqiCells) screens(from, to gomokuPoint) int {
	dx, dy := xiangqiSign(to.x-from.x), xiangqiSign(to.y-from.y)
	count := 0
	for x, y := from.x+dx, from.y+dy; x != to.x || y != to.y; x, y = x+dx, y+dy {
		if b[y][x].role != xiangqiNone { count++ }
	}
	return count
}

// reaches implements piece geometry. The long-range king attack is used only to test check.
func (b *xiangqiCells) reaches(from, to gomokuPoint, kingAttack bool) bool {
	if from == to || !xiangqiInBounds(from) || !xiangqiInBounds(to) { return false }
	p, dst := b[from.y][from.x], b[to.y][to.x]
	if p.role == xiangqiNone || dst.side == p.side { return false }
	dx, dy := to.x-from.x, to.y-from.y
	ax, ay := xiangqiAbs(dx), xiangqiAbs(dy)
	switch p.role {
	case xiangqiKing:
		if kingAttack && dst.role == xiangqiKing && dx == 0 && b.screens(from, to) == 0 { return true }
		return ax+ay == 1 && xiangqiPalace(to, p.side)
	case xiangqiAdvisor:
		return ax == 1 && ay == 1 && xiangqiPalace(to, p.side)
	case xiangqiElephant:
		return ax == 2 && ay == 2 && xiangqiHome(to.y, p.side) && b[from.y+dy/2][from.x+dx/2].role == xiangqiNone
	case xiangqiHorse:
		if ax == 2 && ay == 1 { return b[from.y][from.x+dx/2].role == xiangqiNone }
		if ax == 1 && ay == 2 { return b[from.y+dy/2][from.x].role == xiangqiNone }
	case xiangqiRook:
		return (dx == 0 || dy == 0) && b.screens(from, to) == 0
	case xiangqiCannon:
		if dx != 0 && dy != 0 { return false }
		n := b.screens(from, to)
		if dst.role == xiangqiNone { return n == 0 }
		return n == 1
	case xiangqiPawn:
		forward := 1
		if p.side == xiangqiBlack { forward = -1 }
		return dx == 0 && dy == forward || ay == 0 && ax == 1 && !xiangqiHome(from.y, p.side)
	}
	return false
}

func (b *xiangqiCells) inCheck(side gomokuStone) bool {
	king := gomokuPoint{-1, -1}
	for y, row := range b {
		for x, p := range row {
			if p.side == side && p.role == xiangqiKing { king = gomokuPoint{x, y} }
		}
	}
	if !xiangqiInBounds(king) { return true }
	for y, row := range b {
		for x, p := range row {
			if p.side == side.other() && b.reaches(gomokuPoint{x, y}, king, true) { return true }
		}
	}
	return false
}

func (b *xiangqiCells) legal(from, to gomokuPoint, side gomokuStone) bool {
	if !b.reaches(from, to, false) { return false }
	if b[from.y][from.x].side != side || b[to.y][to.x].role == xiangqiKing { return false }
	trial := *b
	trial[to.y][to.x], trial[from.y][from.x] = trial[from.y][from.x], xiangqiPiece{}
	return !trial.inCheck(side)
}

func (b *xiangqiCells) hasMove(side gomokuStone) bool {
	for y, row := range b {
		for x, piece := range row {
			if piece.side != side { continue }
			from := gomokuPoint{x, y}
			for ty := 0; ty < xiangqiRows; ty++ {
				for tx := 0; tx < xiangqiCols; tx++ {
					if b.legal(from, gomokuPoint{tx, ty}, side) { return true }
				}
			}
		}
	}
	return false
}

func (p xiangqiPiece) name() string {
	if p.side == xiangqiRed {
		return [...]string{"", "帅", "仕", "相", "马", "车", "炮", "兵"}[p.role]
	}
	return [...]string{"", "将", "士", "象", "马", "车", "炮", "卒"}[p.role]
}
