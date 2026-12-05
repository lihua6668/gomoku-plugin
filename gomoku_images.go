package main

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"sync"
	"os"
	"path/filepath"
	"strconv"

	"github.com/fogleman/gg"
)

const gomokuImageSize = 700

var gomokuPNGPool = sync.Pool{New:func()any{return new(bytes.Buffer)}}

func gomokuCopyCanvas(src *image.RGBA)*gg.Context{
 dst:=image.NewRGBA(src.Bounds())
 draw.Draw(dst,dst.Bounds(),src,src.Bounds().Min,draw.Src)
 return gg.NewContextForRGBA(dst)
}

func gomokuDrawBoard(b gomokuBoard) *gg.Context {
	dc := gg.NewContext(gomokuImageSize, gomokuImageSize)
	const margin, step = 63.0, 41.0
	const edge = margin + (gomokuSize-1)*step
	wood := gg.NewLinearGradient(0, 0, gomokuImageSize, gomokuImageSize)
	wood.AddColorStop(0, color.RGBA{255, 223, 157, 255})
	wood.AddColorStop(1, color.RGBA{211, 155, 90, 255})
	dc.SetHexColor("#34251b")
	dc.Clear()
	dc.DrawRoundedRectangle(9, 9, gomokuImageSize-18, gomokuImageSize-18, 13)
	dc.SetFillStyle(wood)
	dc.Fill()
	if root := os.Getenv("WINDIR"); root != "" {
		for _, name := range []string{"segoeui.ttf", "arial.ttf"} {
			if dc.LoadFontFace(filepath.Join(root, "Fonts", name), 19) == nil { break }
		}
	}
	dc.SetHexColor("#614021")
	for i := 0; i < gomokuSize; i++ {
		v := margin + float64(i)*step
		dc.SetLineWidth(1.35)
		if i == 0 || i == gomokuSize-1 { dc.SetLineWidth(2.1) }
		dc.DrawLine(margin, v, edge, v)
		dc.DrawLine(v, margin, v, edge)
		dc.Stroke()
		col, row := string(rune('A'+i)), strconv.Itoa(i+1)
		dc.DrawStringAnchored(col, v, margin-30, .5, .5)
		dc.DrawStringAnchored(col, v, edge+30, .5, .5)
		dc.DrawStringAnchored(row, margin-30, v, .5, .5)
		dc.DrawStringAnchored(row, edge+30, v, .5, .5)
	}
	for _, p := range [...]gomokuPoint{{3, 3}, {11, 3}, {7, 7}, {3, 11}, {11, 11}} {
		dc.DrawCircle(margin+step*float64(p.x), margin+step*float64(p.y), 4.4)
		dc.Fill()
	}
	for row, cells := range b.cells {
		for col, side := range cells {
			if side == gomokuEmpty { continue }
			x, y := margin+step*float64(col), margin+step*float64(row)
			dc.DrawCircle(x+1.2, y+2.4, 17.6)
			dc.SetRGBA255(55, 33, 17, 85)
			dc.Fill()
			g := gg.NewRadialGradient(x-6, y-7, 1, x, y, 17)
			var outline string
			if side == gomokuBlack {
				g.AddColorStop(0, color.RGBA{112, 118, 124, 255})
				g.AddColorStop(1, color.RGBA{20, 23, 27, 255})
				outline = "#101318"
			} else {
				g.AddColorStop(0, color.RGBA{255, 255, 255, 255})
				g.AddColorStop(1, color.RGBA{229, 226, 217, 255})
				outline = "#746d60"
			}
			dc.DrawCircle(x, y, 17)
			dc.SetFillStyle(g)
			dc.FillPreserve()
			dc.SetHexColor(outline)
			dc.SetLineWidth(1.5)
			dc.Stroke()
		}
	}
	if b.moves > 0 {
		x, y := margin+step*float64(b.last.x), margin+step*float64(b.last.y)
		dc.SetHexColor("#ae211c")
		dc.SetLineWidth(2.4)
		dc.DrawRoundedRectangle(x-19.4, y-19.4, 38.8, 38.8, 5)
		dc.Stroke()
	}
	return dc
}

func gomokuWriteBoard(dir string, n gomokuNotice) (string, error) {
	if err := os.MkdirAll(dir, 0700); err != nil { return "", err }
	pattern := "gomoku-board-*.png"
	if n.game == marketChess { pattern = "gomoku-board-*.jpg" }
	f, err := os.CreateTemp(dir, pattern)
	if err != nil { return "", err }
	path := f.Name()
	var drawing *gg.Context
	switch n.game {
	case drinkChallenge:
		_, err = f.Write(drinkPanelPNG(n))
	case chineseChess: drawing = xiangqiDrawBoard(n.xiangqi)
	case jungleChess: drawing = jungleDrawBoard(n.jungle)
	case ticChess: drawing = ticDraw(n.tic)
	case militaryChess: drawing = militaryDraw(n.military)
	case westernChess: drawing = westernDrawBoard(n.western)
	case flightChess: drawing = flightDraw(n.flight,n.next,n.brand)
	case marketChess: drawing = marketDraw(n.market,n.next,n.brand)
	case planeChess,planeMatchChess: drawing = planeDrawPublic(n.plane)
	case mineChess: drawing = mineDrawNotice(n)
	case weiqiChess: drawing = weiqiDraw(n.weiqi)
	case numberBomb: drawing = bombDraw(n)
	default: drawing = gomokuDrawBoard(n.board)
	}
	if drawing != nil {
		if n.game == marketChess {
			// This board is opaque and uses illustrated art; keep its full dimensions with a smaller upload.
			err = jpeg.Encode(f, drawing.Image(), &jpeg.Options{Quality: 88})
		} else {
			buf:=gomokuPNGPool.Get().(*bytes.Buffer);buf.Reset()
			err=drawing.EncodePNG(buf)
			if err==nil{_,err=f.Write(buf.Bytes())}
			buf.Reset();gomokuPNGPool.Put(buf)
		}
	}
	closeErr := f.Close()
	if err == nil { err = closeErr }
	if err != nil { _ = os.Remove(path); return "", err }
	return path, nil
}
