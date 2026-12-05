package main

import "strconv"

const gomokuSize = 15

type gomokuPoint struct{ x, y int }
type gomokuStone uint8

const (
	gomokuEmpty gomokuStone = iota
	gomokuBlack
	gomokuWhite
)

func (s gomokuStone) other() gomokuStone { return gomokuBlack + gomokuWhite - s }

func (s gomokuStone) name() string {
	if s == gomokuBlack {
		return "黑方"
	}
	return "白方"
}

func (p gomokuPoint) valid() bool {
	return p.x >= 0 && p.x < gomokuSize && p.y >= 0 && p.y < gomokuSize
}

func (p gomokuPoint) String() string {
	return string(rune('A'+p.x)) + strconv.Itoa(p.y+1)
}

func gomokuParsePoint(s string) (gomokuPoint, bool) { return chessParsePoint(s, gomokuSize) }

func chessParsePoint(s string, size int) (gomokuPoint, bool) {
	if len(s) < 2 || len(s) > 3 {
		return gomokuPoint{}, false
	}
	col, row := s[0], s[1:]
	if col >= '0' && col <= '9' {
		col, row = s[len(s)-1], s[:len(s)-1]
	}
	if col >= 'a' && col <= 'z' {
		col -= 'a' - 'A'
	}
	if col < 'A' || int(col-'A') >= size || row[0] < '1' || row[0] > '9' {
		return gomokuPoint{}, false
	}
	y := int(row[0] - '0')
	if len(row) == 2 {
		if row[1] < '0' || row[1] > '9' {
			return gomokuPoint{}, false
		}
		y = y*10 + int(row[1]-'0')
	}
	p := gomokuPoint{int(col - 'A'), y - 1}
	return p, y <= size
}

type gomokuBoard struct {
	cells [gomokuSize][gomokuSize]gomokuStone
	moves int
	last  gomokuPoint
}

func (b *gomokuBoard) fiveFrom(p gomokuPoint) bool {
	if !p.valid() || b.cells[p.y][p.x] == gomokuEmpty {
		return false
	}
	side := b.cells[p.y][p.x]
	for _, d := range [...]gomokuPoint{{1, 0}, {0, 1}, {1, 1}, {1, -1}} {
		n := 1
		for _, sign := range [...]int{-1, 1} {
			dx, dy := d.x*sign, d.y*sign
			for q := (gomokuPoint{p.x + dx, p.y + dy}); q.valid() && b.cells[q.y][q.x] == side; {
				n++
				q.x += dx
				q.y += dy
			}
		}
		if n >= 5 {
			return true
		}
	}
	return false
}
