package main

import (
 "github.com/fogleman/gg"
 "golang.org/x/image/font"
)

// Fit the whole name without changing the dimensions of the board or moving its cells.
func gomokuDrawTitle(d *gg.Context, face font.Face, title string, x, y, maxWidth float64, ink string) {
 d.Push()
 defer d.Pop()
 d.SetFontFace(face)
 if width, _ := d.MeasureString(title); width > maxWidth {
  d.ScaleAbout(maxWidth/width, 1, x, y)
 }
 extraLabel(d, face, title, x, y, ink)
}
