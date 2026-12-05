package main

import (
 "bytes"
 _ "embed"
 "image"
 "image/png"
 "strconv"
 "sync"

 "github.com/fogleman/gg"
 "golang.org/x/image/draw"
 "golang.org/x/image/font"
 "golang.org/x/image/font/basicfont"
)

//go:embed assets/2c631659-7a10-455f-bf13-0421c821cfbe/resource.png
var mineArt []byte

var mineBackdrop = sync.OnceValue(func() image.Image {
 src, err := png.Decode(bytes.NewReader(mineArt))
 if err != nil { return nil }
 dst := image.NewRGBA(image.Rect(0,0,gomokuImageSize,gomokuImageSize))
 draw.ApproxBiLinear.Scale(dst,dst.Bounds(),src,src.Bounds(),draw.Src,nil)
 return dst
})

var mineNumberInk = [...]string{"", "#1c5996", "#246344", "#a02e35", "#563477", "#8e4419", "#11696e", "#282e39", "#4f5355"}

const mineSideHeader = 44
const mineDualImageHeight = 2 * (gomokuImageSize + mineSideHeader)

func mineDrawNotice(n gomokuNotice) *gg.Context {
 if n.mine.mode != mineDual { return mineDraw(n.mine.boards[0], n.stage) }
 d := gg.NewContext(gomokuImageSize, mineDualImageHeight)
 for i,b := range n.mine.boards {
  side := gomokuStone(i+1)
  label,bg,ink := gomokuSideBadgeStyle(mineChess, side)
  y := i * (gomokuImageSize + mineSideHeader)
  extraTile(d, 0, float64(y), gomokuImageSize, mineSideHeader, bg)
  d.DrawImage(mineDraw(b,n.stage).Image(),0,y+mineSideHeader)
  if ft:=xiangqiChineseFont(); ft!=nil {
   if face,err:=xiangqiFontFace(ft,24); err==nil {
    extraLabel(d,face,label+"雷盘",gomokuImageSize/2,float64(y)+mineSideHeader/2,ink)
    face.Close()
    continue
   }
  }
  fallback:="BLACK BOARD"
  if side==gomokuWhite { fallback="WHITE BOARD" }
  extraLabel(d,basicfont.Face7x13,fallback,gomokuImageSize/2,float64(y)+mineSideHeader/2,ink)
 }
 return d
}

func mineDraw(b minePublic, stage gomokuStage) *gg.Context {
 d:=gg.NewContext(gomokuImageSize,gomokuImageSize)
 d.SetHexColor("#284541"); d.Clear()
 if art:=mineBackdrop(); art!=nil {d.DrawImage(art,0,0)}
 const left,top,edge=65.0,68.0,570.0
 size:=int(b.spec)
 if !b.spec.valid() {return d}
 step:=edge/float64(size)
 d.DrawRoundedRectangle(33,31,634,640,15)
 d.SetHexColor("#f8efdaef");d.FillPreserve()
 d.SetHexColor("#60492e");d.SetLineWidth(3);d.Stroke()
 d.DrawRoundedRectangle(40,38,620,626,11)
 d.SetHexColor("#ac8d5c");d.SetLineWidth(1);d.Stroke()
 var axis,number font.Face=basicfont.Face7x13,basicfont.Face7x13
 if ft:=xiangqiChineseFont();ft!=nil {
  if f,err:=xiangqiFontFace(ft,19);err==nil {axis=f;defer f.Close()}
  if f,err:=xiangqiFontFace(ft,25);err==nil {number=f;defer f.Close()}
 }
 extraTile(d,left-2,top-2,edge+4,edge+4,"#635c49")
 for i:=0;i<size;i++ {
  mid:=(float64(i)+.5)*step
  extraLabel(d,axis,string(rune('A'+i)),left+mid,54,"#343d36")
  extraLabel(d,axis,strconv.Itoa(i+1),51,top+mid,"#343d36")
 }
 for y:=0;y<size;y++ {
  for x,mark:=range b.cells[y][:size] {
   xx,yy:=left+step*float64(x),top+step*float64(y)
   cx,cy:=xx+step/2,yy+step/2
   switch mark {
   case 0:
    tile:="#8ca299"
    if (x+y)%2!=0 {tile="#a1b2a4"}
    extraTile(d,xx,yy,step-1,step-1,tile)
    extraTile(d,xx+2,yy+2,step-5,2,"#d1dacd")
    extraTile(d,xx+2,yy+step-5,step-5,2,"#6b847b")
   case mineHit:
    extraTile(d,xx,yy,step-1,step-1,"#f3b4a1")
    d.SetHexColor("#812839")
    d.DrawCircle(cx,cy,12);d.Fill()
    extraLabel(d,number,"!",cx,cy,"#fff7e7")
   case mineFinal:
    extraTile(d,xx,yy,step-1,step-1,"#e4d8bd")
    d.SetHexColor("#716149")
    d.DrawCircle(cx,cy,8);d.Fill()
   default:
    extraTile(d,xx,yy,step-1,step-1,"#f9efdc")
    if mark>1 {extraLabel(d,number,strconv.Itoa(int(mark-1)),cx,cy,mineNumberInk[mark-1])}
   }
   if b.moves>0 && b.last==(gomokuPoint{x,y}) {
    d.SetHexColor("#fff5e3");d.SetLineWidth(5);d.DrawRoundedRectangle(xx+3,yy+3,step-7,step-7,4);d.Stroke()
    d.SetHexColor("#be2338");d.SetLineWidth(2.5);d.DrawRoundedRectangle(xx+3,yy+3,step-7,step-7,4);d.Stroke()
   }
  }
 }
 status:=strconv.Itoa(size)+" x "+strconv.Itoa(size)+"   /   "+strconv.Itoa(b.spec.mines())+" MINES"
 if stage==gomokuFinished {status+="   /   FINAL"}
 extraLabel(d,axis,status,350,651,"#3a4c42")
 return d
}
