package main

import (
 "os"
 "path/filepath"
 "strconv"

 "github.com/fogleman/gg"
)

func jungleDrawBoard(b jungleBoard) *gg.Context {
 dc := gg.NewContext(gomokuImageSize,gomokuImageSize)
 const step, left, top = 66, 119, 53
 center := func(p gomokuPoint)(float64,float64) {
  return left+step*(float64(p.x)+.5),top+step*(float64(jungleRows-1-p.y)+.5)
 }
 dc.SetHexColor("#2f281d")
 dc.Clear()
 dc.SetHexColor("#efe0b5")
 dc.DrawRoundedRectangle(15,15,670,670,22)
 dc.Fill()
 if root := os.Getenv("WINDIR"); root != "" {
  _ = dc.LoadFontFace(filepath.Join(root,"Fonts","segoeui.ttf"),18)
 }
 art := jungleLoadArt()
 for y,row := range b.cells {
  for x,piece := range row {
   p := gomokuPoint{x,y}
   cx,cy := center(p)
   fill := "#dae2ab"
   if (x+y)%2 == 1 { fill = "#e4e8b9" }
   den,trap := jungleDen(p),jungleTrap(p)
   switch {
   case jungleWater(p): fill = "#79bdda"
   case den != gomokuEmpty: fill = "#766051"
   case trap != gomokuEmpty: fill = "#d9a262"
   }
   dc.DrawRectangle(cx-step/2,cy-step/2,step,step)
   dc.SetHexColor(fill)
   dc.FillPreserve()
   dc.SetHexColor("#857952")
   dc.SetLineWidth(1.5)
   dc.Stroke()
   switch {
   case den != gomokuEmpty:
    dc.SetHexColor("#34261e")
    dc.DrawRoundedRectangle(cx-17,cy-15,34,30,12)
    dc.Fill()
   case trap != gomokuEmpty:
    dc.SetHexColor("#80572d")
    dc.DrawRegularPolygon(4,cx,cy,17,0)
    dc.SetLineWidth(2)
    dc.Stroke()
   case jungleWater(p):
    dc.SetHexColor("#b5e0ee")
    for _,dy := range [...]float64{-8,8} {
     dc.MoveTo(cx-17,cy+dy)
     dc.QuadraticTo(cx-9,cy+dy-7,cx,cy+dy)
     dc.QuadraticTo(cx+9,cy+dy+7,cx+17,cy+dy)
     dc.SetLineWidth(2)
     dc.Stroke()
    }
   }
   if piece.role == jungleNone { continue }
   dc.DrawCircle(cx,cy,27)
   dc.SetHexColor("#fff3df")
   if piece.side == gomokuWhite { dc.SetHexColor("#e7f7ff") }
   dc.FillPreserve()
   dc.SetHexColor("#b72b30")
   if piece.side == gomokuWhite { dc.SetHexColor("#2156a0") }
   dc.SetLineWidth(3.5)
   dc.Stroke()
   if im := art.icons[piece.role]; im != nil { dc.DrawImageAnchored(im,int(cx),int(cy),.5,.5) }
  }
 }
 dc.SetHexColor("#493d29")
 for x:=0; x<jungleCols; x++ {
  cx,_ := center(gomokuPoint{x,0})
  label:=string(rune('A'+x))
  dc.DrawStringAnchored(label,cx,top-17,.5,.5)
  dc.DrawStringAnchored(label,cx,top+jungleRows*step+17,.5,.5)
 }
 for y:=0; y<jungleRows; y++ {
  _,cy := center(gomokuPoint{0,y})
  label:=strconv.Itoa(y+1)
  dc.DrawStringAnchored(label,left-22,cy,.5,.5)
  dc.DrawStringAnchored(label,left+jungleCols*step+22,cy,.5,.5)
 }
 if b.moves > 0 {
  for i,p := range [...]gomokuPoint{b.from,b.to} {
   cx,cy := center(p)
   dc.SetHexColor("#5b3c0a")
   dc.SetLineWidth(5)
   dc.DrawRoundedRectangle(cx-30,cy-30,60,60,5)
   dc.Stroke()
   dc.SetHexColor("#ffd55c")
   dc.SetLineWidth(2)
   if i==0 { dc.SetDash(5,4) } else { dc.SetDash() }
   dc.DrawRoundedRectangle(cx-30,cy-30,60,60,5)
   dc.Stroke()
  }
 }
 return dc
}
