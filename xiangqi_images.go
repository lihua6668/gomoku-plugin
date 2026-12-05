package main

import (
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"sync"

	"github.com/fogleman/gg"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
)

var xiangqiFonts struct {
	once sync.Once
	cjk *opentype.Font
}

func xiangqiChineseFont() *opentype.Font {
	xiangqiFonts.once.Do(func() {
		root := os.Getenv("WINDIR")
		if root == "" { return }
		for _, name := range [...]string{"msyh.ttc", "simsun.ttc", "simhei.ttf", "Deng.ttf"} {
			data, err := os.ReadFile(filepath.Join(root, "Fonts", name))
			if err != nil { continue }
			collection, err := opentype.ParseCollection(data)
			if err != nil { continue }
			for i := 0; i < collection.NumFonts(); i++ {
				f, err := collection.Font(i)
				if err != nil { continue }
				var buf sfnt.Buffer
				ok := true
				for _, r := range "楚河汉界帅仕相马车炮兵将士象卒" {
					id, err := f.GlyphIndex(&buf, r)
					if err != nil || id == 0 { ok = false; break }
				}
				if ok { xiangqiFonts.cjk = f; return }
			}
		}
	})
	return xiangqiFonts.cjk
}

func xiangqiFontFace(f *opentype.Font, size float64) (font.Face, error) {
	return opentype.NewFace(f, &opentype.FaceOptions{Size:size, DPI:72, Hinting:font.HintingFull})
}

// 按字形的可见边界居中，不用行高推算基线，以免中文笔画偏下。
// face 必须与 dc 当前的字体一致；cx、cy 是文字轮廓的目标中心。
func xiangqiDrawCenteredText(dc *gg.Context, face font.Face, text string, cx, cy float64) {
	bounds, _ := font.BoundString(face, text)
	dc.DrawString(text, cx-float64(bounds.Min.X+bounds.Max.X)/128, cy-float64(bounds.Min.Y+bounds.Max.Y)/128)
}

func xiangqiDrawBoard(b xiangqiBoard) *gg.Context {
	dc := gg.NewContext(gomokuImageSize, gomokuImageSize)
	const left, top, xStep, yStep, riverStep = 86.0, 62.0, 66.0, 60.0, 96.0
	const right, bottom = left+8*xStep, top+8*yStep+riverStep
	px := func(x int) float64 { return left+float64(x)*xStep }
	py := func(y int) float64 {
		v := bottom-float64(y)*yStep
		// 河道留出文字、棋子及末手框之间的间距。
		if y >= 5 { v -= riverStep-yStep }
		return v
	}
	wood := gg.NewLinearGradient(0, 0, gomokuImageSize, gomokuImageSize)
	wood.AddColorStop(0, color.RGBA{255, 236, 190, 255})
	wood.AddColorStop(1, color.RGBA{210, 154, 92, 255})
	dc.SetHexColor("#3c2a1c")
	dc.Clear()
	dc.DrawRoundedRectangle(10, 10, gomokuImageSize-20, gomokuImageSize-20, 15)
	dc.SetFillStyle(wood)
	dc.Fill()
	dc.SetHexColor("#694324")
	dc.SetLineWidth(1.6)
	for y := 0; y < xiangqiRows; y++ { dc.DrawLine(left, py(y), right, py(y)) }
	for x := 0; x < xiangqiCols; x++ {
		if x == 0 || x == 8 { dc.DrawLine(px(x), top, px(x), bottom); continue }
		dc.DrawLine(px(x), py(9), px(x), py(5))
		dc.DrawLine(px(x), py(4), px(x), py(0))
	}
	for _, y := range [...]int{0, 7} {
		dc.DrawLine(px(3), py(y), px(5), py(y+2))
		dc.DrawLine(px(5), py(y), px(3), py(y+2))
	}
	dc.Stroke()
	dc.SetLineWidth(2.4)
	dc.DrawRectangle(left-5, top-5, right-left+10, bottom-top+10)
	dc.Stroke()
	var labelFace font.Face = basicfont.Face7x13
	if root := os.Getenv("WINDIR"); root != "" {
		for _, name := range [...]string{"segoeui.ttf", "arial.ttf"} {
			if face, err := gg.LoadFontFace(filepath.Join(root, "Fonts", name), 18); err == nil {
				labelFace = face
				defer face.Close()
				break
			}
		}
	}
	dc.SetFontFace(labelFace)
	for x := 0; x < xiangqiCols; x++ {
		label := string(rune('A'+x))
		xiangqiDrawCenteredText(dc, labelFace, label, px(x), top-39)
		xiangqiDrawCenteredText(dc, labelFace, label, px(x), bottom+39)
	}
	for y := 0; y < xiangqiRows; y++ {
		label := strconv.Itoa(y+1)
		xiangqiDrawCenteredText(dc, labelFace, label, left-45, py(y))
		xiangqiDrawCenteredText(dc, labelFace, label, right+45, py(y))
	}
	chinese := false
	pieceFace := labelFace
	if f := xiangqiChineseFont(); f != nil {
		if face, err := xiangqiFontFace(f, 31); err == nil {
			pieceFace = face
			defer face.Close()
			chinese = true
		}
	}
	dc.SetFontFace(pieceFace)
	riverLeft, riverRight := "CHU RIVER", "HAN BORDER"
	if chinese { riverLeft, riverRight = "楚 河", "汉 界" }
	riverY := (py(4) + py(5)) / 2
	xiangqiDrawCenteredText(dc, pieceFace, riverLeft, px(2), riverY)
	xiangqiDrawCenteredText(dc, pieceFace, riverRight, px(6), riverY)
	if b.moves > 0 {
		x, y := px(b.from.x), py(b.from.y)
		dc.SetHexColor("#98512c")
		dc.SetLineWidth(2)
		dc.SetDash(4, 3)
		dc.DrawCircle(x, y, 23)
		dc.Stroke()
		dc.SetDash()
	}
	for y, row := range b.cells {
		for x, piece := range row {
			if piece.role == xiangqiNone { continue }
			cx, cy := px(x), py(y)
			dc.SetRGBA255(66, 40, 22, 96)
			dc.DrawCircle(cx+1.5, cy+2.8, 25)
			dc.Fill()
			dc.SetHexColor("#ffeac1")
			dc.DrawCircle(cx, cy, 25)
			dc.FillPreserve()
			if piece.side == xiangqiRed { dc.SetHexColor("#a62323") } else { dc.SetHexColor("#272420") }
			dc.SetLineWidth(2.4)
			dc.Stroke()
			dc.DrawCircle(cx, cy, 21)
			dc.SetLineWidth(.9)
			dc.Stroke()
			label := piece.name()
			if !chinese { label = [...]string{"", "K", "A", "E", "H", "R", "C", "P"}[piece.role] }
			xiangqiDrawCenteredText(dc, pieceFace, label, cx, cy)
		}
	}
	if b.moves > 0 {
		x, y := px(b.to.x), py(b.to.y)
		dc.SetHexColor("#b92925")
		dc.SetLineWidth(2.5)
		dc.DrawRoundedRectangle(x-29, y-29, 58, 58, 7)
		dc.Stroke()
	}
	return dc
}
