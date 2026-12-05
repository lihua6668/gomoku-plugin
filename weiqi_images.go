package main

import (
 "fmt"

 "github.com/fogleman/gg"
 "golang.org/x/image/font/basicfont"
)

func weiqiDraw(b weiqiBoard) *gg.Context {
 d:=extraCanvas()
 n:=b.size
 if n!=9 && n!=13 && n!=19 {return d}
 const edge=58.0
 step:=(700-2*edge)/float64(n-1)
 d.SetHexColor("#e0ad68");d.DrawRoundedRectangle(19,19,662,662,18);d.Fill()
 point:=func(i,j int)(float64,float64){return edge+float64(i)*step,700-edge-float64(j)*step}
 for i:=0;i<n;i++ {
  x,y:=point(i,i); d.SetHexColor("#553a25");d.SetLineWidth(1.2)
  d.DrawLine(edge,y,700-edge,y);d.DrawLine(x,edge,x,700-edge);d.Stroke()
  for _,by:=range []float64{edge-16,716-edge} {extraLabel(d,basicfont.Face7x13,string(rune('A'+i)),x,by,"#322014")}
  for _,bx:=range []float64{edge-18,718-edge} {extraLabel(d,basicfont.Face7x13,fmt.Sprint(i+1),bx,y,"#322014")}
 }
 off:=3;if n==9 {off=2}
 for _,i:=range []int{off,n/2,n-1-off} {for _,j:=range []int{off,n/2,n-1-off} {
  if n!=19 && (i==n/2)!=(j==n/2) {continue}
  x,y:=point(i,j);d.SetHexColor("#553a25");d.DrawCircle(x,y,3.6);d.Fill()
 }}
 r:=step*.44
 for i,s:=range b.cells[:n*n] {
  if s==gomokuEmpty {continue}
  x,y:=point(i%n,i/n)
  base,light,outline:="#1c2129","#485363","#0d131b"
  if s==gomokuWhite {base,light,outline="#f7eee0","#ffffff","#827466"}
  d.SetHexColor(base);d.DrawCircle(x,y,r);d.FillPreserve();d.SetHexColor(outline);d.SetLineWidth(1.2);d.Stroke()
  d.SetHexColor(light);d.DrawEllipse(x-r*.22,y-r*.33,r*.37,r*.16);d.Fill()
  if b.dead[i] {
   d.SetHexColor("#d73c37");d.SetLineWidth(3);a:=r*.52
   d.DrawLine(x-a,y-a,x+a,y+a);d.DrawLine(x+a,y-a,x-a,y+a);d.Stroke()
  } else if b.last==i {d.SetHexColor("#ee4f40");d.DrawCircle(x,y,4.5);d.Fill()}
 }
 if b.scoring {
  black,white:=b.score();extraLabel(d,basicfont.Face7x13,fmt.Sprintf("BLACK %d  /  WHITE %.1f",black,float64(white)+7.5),350,671,"#322014")
 }
 return d
}
