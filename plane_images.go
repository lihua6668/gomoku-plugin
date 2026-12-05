package main

import (
 "bytes"
 _ "embed"
 "fmt"
 "image"
 "image/png"
 "os"
 "sync"

 "github.com/fogleman/gg"
 "golang.org/x/image/draw"
 "golang.org/x/image/font"
 "golang.org/x/image/font/basicfont"
)

//go:embed assets/875b1321-bd59-4b3c-92de-7ed5a532120f/resource.png
var planeArt []byte

const planeBoardWidth=640
const planePublicHeight=1250
const planePrivateHeight=650

var planeBackdrop=sync.OnceValue(func() image.Image{
 im,err:=png.Decode(bytes.NewReader(planeArt));if err!=nil{return nil};return im
})

func planeScaledBackdrop(h int) func() *image.RGBA {
 return sync.OnceValue(func() *image.RGBA {
  src:=planeBackdrop();if src==nil{return nil}
  dst:=image.NewRGBA(image.Rect(0,0,planeBoardWidth,h))
  b:=src.Bounds();cropH:=min(b.Dy(),b.Dx()*h/planeBoardWidth);cropW:=min(b.Dx(),b.Dy()*planeBoardWidth/h)
  x,y:=(b.Dx()-cropW)/2,(b.Dy()-cropH)/2
  draw.ApproxBiLinear.Scale(dst,dst.Bounds(),src,image.Rect(x,y,x+cropW,y+cropH).Add(b.Min),draw.Src,nil)
  return dst
 })
}

var planeBackdrops = map[int]func() *image.RGBA{
 planePublicHeight:planeScaledBackdrop(planePublicHeight), planePrivateHeight:planeScaledBackdrop(planePrivateHeight),
 990:planeScaledBackdrop(990), 690:planeScaledBackdrop(690),
}

func planeCanvas(h int)*gg.Context{
 if get:=planeBackdrops[h];get!=nil {
  if src:=get();src!=nil{return gomokuCopyCanvas(src)}
 }
 d:=gg.NewContext(planeBoardWidth,h);d.SetHexColor("#dbefe9");d.Clear()
 return d
}

func planeDrawPlacedCell(d *gg.Context, cx, cy, step float64, accent string, head bool) {
 span:=step-4
 d.SetHexColor(accent);d.DrawRoundedRectangle(cx-span/2,cy-span/2,span,span,4);d.Fill()
 if head {d.SetHexColor("#fff5c2");d.DrawCircle(cx,cy,8);d.Fill()}
}

func planeDrawGrid(d *gg.Context, cells planeGrid, answer *planeGrid, spec boardSpec, top float64, title, fallback, accent string, private bool, last gomokuPoint){
 const left,edge=80.0,510.0
 if !spec.valid() { return }
 size:=int(spec)
 step:=edge/float64(size)
 var f,heading font.Face=basicfont.Face7x13,basicfont.Face7x13
 if ft:=xiangqiChineseFont();ft!=nil {
  if x,err:=xiangqiFontFace(ft,20);err==nil {f=x;defer x.Close()}
  if x,err:=xiangqiFontFace(ft,26);err==nil {heading=x;defer x.Close();fallback=title}
 }
 d.DrawRoundedRectangle(40,top-78,568,edge+94,17)
 d.SetHexColor("#f4fbf2ef");d.FillPreserve();d.SetLineWidth(2);d.SetHexColor(accent);d.Stroke()
 extraLabel(d,heading,fallback,320,top-52,accent)
 base := "#e0ebe6" // Unattacked cells must be distinct from white misses.
 if private { base = "#fafcf4" }
 d.SetHexColor(base);d.DrawRectangle(left,top,edge,edge);d.Fill()
 for i:=0;i<=size;i++ {
  x,y:=left+float64(i)*step,top+float64(i)*step
  d.SetHexColor("#90aea7");d.SetLineWidth(1)
  d.DrawLine(x,top,x,top+edge);d.DrawLine(left,y,left+edge,y);d.Stroke()
  if i<size {
   extraLabel(d,f,string(rune('A'+i)),x+step/2,top-15,"#224d46")
   extraLabel(d,f,fmt.Sprint(i+1),left-18,y+step/2,"#224d46")
  }
 }
 for y:=0;y<size;y++ {for x,mark:=range cells[y][:size] {
  cx,cy:=left+(float64(x)+.5)*step,top+(float64(y)+.5)*step
  if answer!=nil && (*answer)[y][x]!=planeUnknown {
   span:=step-4
   fill:="#c1e6d9"
   if accent==planeSideColor(gomokuWhite) {fill="#f0c9c8"}
   d.SetHexColor(fill);d.DrawRoundedRectangle(cx-span/2,cy-span/2,span,span,4);d.Fill()
   if (*answer)[y][x]==planeHead && mark!=planeHead {
    d.SetHexColor(accent);d.DrawCircle(cx,cy,7);d.Fill()
   }
  }
  if mark==planeUnknown {continue}
  if private {
   planeDrawPlacedCell(d,cx,cy,step,accent,mark==planeHead)
   continue
  }
  var fill string
  switch mark {
  case planeMiss: fill = "#ffffff"
  case planeBody: fill = "#337bd6"
  case planeHead: fill = "#e04452"
  default: continue
  }
  span := step-2
  d.SetHexColor(fill);d.DrawRectangle(cx-span/2,cy-span/2,span,span);d.Fill()
  if last==(gomokuPoint{x,y}) {
   span:=step-6
   d.SetHexColor("#bf2838");d.SetLineWidth(2);d.DrawRoundedRectangle(cx-span/2,cy-span/2,span,span,4);d.Stroke()
  }
 }}
}

func planeDrawPublic(b planePublic)*gg.Context{
 d:=planeCanvas(planePublicHeight)
 for side:=gomokuBlack;side<=gomokuWhite;side++ {
  last:=gomokuPoint{-1,-1};if side==b.lastTarget {last=b.last}
  name,ascii:="上盘 · 房主","TOP  /  HOST"
  if side==gomokuWhite {name,ascii="下盘 · 挑战者","BOTTOM  /  GUEST"}
  if b.match {
   if side==gomokuBlack{name,ascii="上盘 · 供赤方翻格","TOP / RED ATTACKS"}else{name,ascii="下盘 · 供青方翻格","BOTTOM / TEAL ATTACKS"}
  }
  var answer *planeGrid
  if b.revealed {answer=&b.answer[side];name+=" · 答案";ascii+=" / ANSWER"}
  planeDrawGrid(d,b.guesses[side],answer,b.spec,100+600*float64(side-1),name,ascii,planeSideColor(side),false,last)
 }
 return d
}

func planeWritePrivate(dir string,b planePlacement)(string,error){
 if err:=os.MkdirAll(dir,0700);err!=nil {return "",err}
 f,err:=os.CreateTemp(dir,"gomoku-board-*.png");if err!=nil{return "",err}
 d:=planeCanvas(planePrivateHeight)
 planeDrawGrid(d,b.cells,nil,b.spec,100,"我的布阵 · 仅私聊可见","MY PRIVATE BOARD","#19685b",true,gomokuPoint{-1,-1})
 err=d.EncodePNG(f)
 if closeErr:=f.Close();err==nil {err=closeErr}
 if err!=nil {_=os.Remove(f.Name());return "",err}
 return f.Name(),nil
}
