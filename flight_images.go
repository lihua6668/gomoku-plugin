package main

import (
 "fmt"
 "image/color"
 "math"
 "sync"

 "github.com/fogleman/gg"
 "golang.org/x/image/font"
 "golang.org/x/image/font/basicfont"
 "golang.org/x/image/font/gofont/gobold"
 "golang.org/x/image/font/opentype"
)

const flightImageWidth = 1040
const flightImageHeight = 1140
const flightCell = 67.0
const flightBoardX = 520.0
const flightBoardY = 590.0

// The middle square is wider than one track tile, as in the reference.
var flightAxis = [...]float64{-6.52,-5.54,-4.56,-3.58,-2.60,-1.62,0,1.62,2.60,3.58,4.56,5.54,6.52}
var flightSkins = [...]struct{light, base, dark, ink uint32}{
 {}, {0xff9681,0xef4c50,0xa82843,0xffffff}, {0xffe897,0xffc83a,0xbd801d,0x352406},
 {0x7fddff,0x26a8e4,0x1869aa,0x102d49}, {0x8bf2bb,0x35ca88,0x16815e,0x102e26},
}

func flightAirportCenter(s int) (float64,float64) {
 return flightCenter(flightRotate(gomokuPoint{11,1},s-1))
}
func flightHangar(s,i int) (float64,float64) {
 x,y:=flightAirportCenter(s)
 return x+float64(i%2*2-1)*35, y-7+float64(i/2)*60
}
func flightCenter(p gomokuPoint) (float64,float64) {
 return flightBoardX+flightCell*flightAxis[p.x],flightBoardY+flightCell*flightAxis[p.y]
}
func flightOffset(x,y float64,n int)(float64,float64){
 for i:=0;i<n;i++{x,y=-y,x};return x,y
}
func flightSiteCenter(site flightSite) (float64,float64) {
 x,y:=flightCenter(site.cell)
 switch site.part {
 case 1: dx,dy:=flightOffset(-13,13,site.rotation);return x+dx,y+dy
 case 2: dx,dy:=flightOffset(-13,-13,site.rotation);return x+dx,y+dy
 case 3: dx,dy:=flightOffset(13,13,site.rotation);return x+dx,y+dy
 case 4: dx,dy:=flightOffset(0,-51,site.rotation);return x+dx,y+dy
 }
 return x,y
}
func flightRGB(c uint32) color.RGBA {return color.RGBA{uint8(c>>16),uint8(c>>8),uint8(c),255}}
func flightGradient(d *gg.Context,x,y,h float64,a,b uint32) {
 g:=gg.NewLinearGradient(x,y,x,y+h);g.AddColorStop(0,flightRGB(a));g.AddColorStop(1,flightRGB(b));d.SetFillStyle(g)
}
func flightBox(d *gg.Context,x,y,w,h,r float64,c string) {
 d.SetHexColor(c);d.DrawRoundedRectangle(x,y,w,h,r);d.Fill()
}
func flightCircle(d *gg.Context,x,y,r float64,c string) {d.SetHexColor(c);d.DrawCircle(x,y,r);d.Fill()}
func flightShaded(d *gg.Context,x,y,w,h,r float64,a,b uint32) {
 d.DrawRoundedRectangle(x,y,w,h,r);flightGradient(d,x,y,h,a,b);d.Fill()
}
func flightTile(d *gg.Context,p gomokuPoint,s int,deep bool) {
 x,y:=flightCenter(p); skin:=flightSkins[s]; a,b:=skin.light,skin.base
 if deep {a,b=skin.base,skin.dark}
 flightBox(d,x-32,y-30,64,64,6,"#071b30")
 flightShaded(d,x-32,y-32,64,63,6,a,b)
 flightBox(d,x-27,y-29,54,2,1,"#ffffff35")
}

func flightWedge(d *gg.Context,site flightSite,s int,vertices [3][2]float64) {
 x,y:=flightCenter(site.cell)
 for i,p:=range vertices {dx,dy:=flightOffset(p[0],p[1],site.rotation);if i==0{d.MoveTo(x+dx,y+dy)}else{d.LineTo(x+dx,y+dy)}}
 d.ClosePath()
 skin:=flightSkins[s];flightGradient(d,x,y-32,64,skin.light,skin.base);d.FillPreserve()
 d.SetHexColor("#082e44");d.SetLineWidth(1.6);d.SetLineJoinRound();d.Stroke()
}
func flightArrow(d *gg.Context,x,y,dx,dy,r float64,c string) {
 l:=math.Hypot(dx,dy);if l==0{return};dx,dy=dx/l,dy/l
 d.SetHexColor(c);d.SetLineWidth(math.Max(2,r*.27));d.SetLineCapRound();d.SetLineJoinRound()
 d.MoveTo(x-r*dx-r*dy,y-r*dy+r*dx);d.LineTo(x+r*.65*dx,y+r*.65*dy);d.LineTo(x-r*dx+r*dy,y-r*dy-r*dx);d.Stroke()
}
var flightBold = sync.OnceValue(func()*opentype.Font{f,_:=opentype.Parse(gobold.TTF);return f})
func flightFace(f *opentype.Font,px float64) font.Face {
 if f!=nil {if face,err:=xiangqiFontFace(f,px);err==nil{return face}}
 return basicfont.Face7x13
}
func flightMainLabels(d *gg.Context,b flightBoard,next gomokuStone,large,small font.Face,brand string) {
 cn:=xiangqiChineseFont(); titleFace,smallFace:=flightFace(cn,34),flightFace(cn,22)
 defer titleFace.Close();defer smallFace.Close()
 title,subtitle,legend:="FLIGHT CLUB","5 / 6 TAKEOFF   ·   6 ROLL AGAIN","GLOW = READY   /   CHEVRONS = SHORTCUT   /   FLAGS = HOME"
 if titleFace!=basicfont.Face7x13 && smallFace!=basicfont.Face7x13 {title,subtitle,legend=brand+" · 飞行棋","掷 5 或 6 起飞   ·   掷 6 再掷","金边可动   /   双箭头为飞行捷径   /   小旗为终点"}else{titleFace,smallFace=large,small}
 flightBox(d,37,30,966,77,21,"#0a213bec")
 gomokuDrawTitle(d,titleFace,title,248,68,382,"#f5fbff")
 extraLabel(d,smallFace,subtitle,597,68,"#d8eafe")
 pips:=b.dice;if pips==0{pips=b.lastDice}
 flightBox(d,884,42,92,52,12,"#173e64")
 flightBox(d,905,46,50,43,9,"#eaf7ff")
 if pips==0 {extraLabel(d,large,"-",930,68,"#193958")} else {
  for _,p:=range [][3]int{{-1,-1,2},{1,1,2},{-1,1,4},{1,-1,4},{-1,0,6},{1,0,6}}{if pips>=p[2]{flightCircle(d,930+float64(12*p[0]),68+float64(11*p[1]),3.2,"#173e64")}}
  if pips%2==1{flightCircle(d,930,68,3.2,"#173e64")}
 }
 if next>0 && int(next)<=b.count {d.SetColor(flightRGB(flightSkins[next].base));d.DrawRoundedRectangle(882,40,96,56,13);d.SetLineWidth(3);d.Stroke()}
 flightBox(d,37,1072,966,44,15,"#0a213bec")
 extraLabel(d,smallFace,legend,520,1094,"#deefff")
}

func flightAirport(d *gg.Context,b flightBoard,s int,next gomokuStone,large,small,cn font.Face) {
 x,y:=flightAirportCenter(s);skin:=flightSkins[s]
 active:=s<=b.count
 flightBox(d,x-82,y-68,164,164,17,"#081728")
 if !active {flightBox(d,x-80,y-70,160,162,15,"#213952")} else {flightShaded(d,x-80,y-70,160,162,15,skin.light,skin.base)}
 if gomokuStone(s)==next && active {d.SetHexColor("#fff2a9");d.SetLineWidth(4);d.DrawRoundedRectangle(x-80,y-70,160,162,15);d.Stroke()}
 flightBox(d,x-68,y-63,136,28,7,"#091d34d9")
 title:=[...]string{"","RED","YELLOW","BLUE","GREEN"}[s]; c:="#f7fbff"
 labelFace:=large
 if cn!=basicfont.Face7x13 {title=flightColors[s]+"方机场";labelFace=cn}
 if !active {c="#a8bed3"}
 if b.rank[s]>0 {title+=fmt.Sprintf("  #%d",b.rank[s])}
 extraLabel(d,labelFace,title,x,y-49,c)
 for i:=0;i<4;i++ {xx,yy:=flightHangar(s,i);flightCircle(d,xx,yy,24,"#091d3460");if active&&i<flightPlaneCount {extraLabel(d,small,fmt.Sprint(i+1),xx,yy,"#ffffffa0")}}
 done:=0; for _,p:=range b.planes[s] {if p==flightFinish{done++}}
 for i:=0;i<flightPlaneCount;i++ {c:="#0c223a87"; if i<done {c="#fff2a9"};flightBox(d,x-37+float64(i)*26,y+81,22,5,2.5,c)}
}

func flightRunways(d *gg.Context) {
 // The colored express strips run horizontally/vertically between inner bends.
 // The lane crossing is not a landing space when using the express strip.
 for side:=gomokuStone(1);side<=4;side++ {
  a:=flightOuter(flightTrack(side,flightExpressFrom));b:=flightOuter(flightTrack(side,flightExpressTo))
  x,y:=flightCenter(a.cell);xx,yy:=flightCenter(b.cell)
  d.SetLineCapButt();d.SetHexColor("#082333");d.SetLineWidth(50);d.DrawLine(x,y,xx,yy);d.Stroke()
  d.SetColor(flightRGB(flightSkins[side].dark));d.SetLineWidth(44);d.DrawLine(x,y,xx,yy);d.Stroke()
  for _,center:=range []float64{.254,.746}{for _,delta:=range []float64{-.022,.022}{k:=center+delta;flightArrow(d,x+k*(xx-x),y+k*(yy-y),xx-x,yy-y,10,"#f5faff")}}
 }
 upper:=[3][2]float64{{-32,-32},{32,-32},{-32,32}}
 lower:=[3][2]float64{{32,32},{32,-32},{-32,32}}
 bevel:=[3][2]float64{{-32,-32},{-32,32},{32,32}}
 for i:=0;i<flightTrackSize;i++ {
  site,s:=flightOuter(i),flightTrackColor(i)
  switch site.part {
  case 1:flightWedge(d,site,s,bevel)
  case 2:flightWedge(d,site,s,upper)
  case 3:flightWedge(d,site,s,lower)
  default:flightTile(d,site.cell,s,false)
  }
 }
 for side:=gomokuStone(1);side<=4;side++ {
  s:=int(side)
  for p:=flightHomeGate+1;p<flightFinish;p++ {flightTile(d,flightApproach(s,p).cell,s,true)}
  gate:=flightOuter(flightTrack(side,flightHomeGate));gx,gy:=flightSiteCenter(gate);hx,hy:=flightSiteCenter(flightApproach(s,flightHomeGate+1))
  flightArrow(d,gx,gy,hx-gx,hy-gy,14,"#fcfbf4")
  entry:=flightOuter(flightTrack(side,1));ex,ey:=flightSiteCenter(entry);xx,yy:=flightSiteCenter(flightOuter(flightTrack(side,2)))
  d.SetHexColor("#fff7d3");d.SetLineWidth(2);d.DrawRoundedRectangle(ex-26,ey-26,52,52,6);d.Stroke()
  flightArrow(d,ex,ey,xx-ex,yy-ey,12,"#fcfbf4")
  for _,p:=range []int{flightExpressFrom,flightExpressTo}{x,y:=flightSiteCenter(flightOuter(flightTrack(side,p)));flightCircle(d,x,y,6,"#fff8da")}
  x,y:=flightCenter(flightRotate(gomokuPoint{6,3},s-1));flightCircle(d,x,y,17,"#082e44");flightCircle(d,x,y,14,"#f7fcff")
 }
 x,y:=flightBoardX,flightBoardY
 flightBox(d,x-78,y-78,156,156,5,"#061a2b")
 corners:=[4][2]float64{{-75,-75},{75,-75},{75,75},{-75,75}}
 for i:=0;i<4;i++ {
  a,b:=corners[i],corners[(i+1)%4];skin:=flightSkins[i+1]
  d.MoveTo(x,y);d.LineTo(x+a[0],y+a[1]);d.LineTo(x+b[0],y+b[1]);d.ClosePath()
  flightGradient(d,x,y-75,150,skin.light,skin.base);d.FillPreserve()
  d.SetHexColor("#082333");d.SetLineWidth(2);d.Stroke()
  endX,endY:=flightSiteCenter(flightApproach(i+1,flightFinish));flightCircle(d,endX,endY,15,"#061a2b45")
  d.SetHexColor("#ffffff");d.SetLineWidth(2);d.DrawLine(endX-5,endY+7,endX-5,endY-8);d.Stroke()
  flightBox(d,endX-4,endY-8,12,8,1,"#fff4cf")
 }
}

func flightToken(d *gg.Context,x,y,r float64,s,i int,ready bool,face font.Face) {
 skin:=flightSkins[s]
 flightCircle(d,x,y+3,r+1,"#061626d9")
 if ready {flightCircle(d,x,y,r+4,"#684120");flightCircle(d,x,y,r+2.5,"#fff48b")} else {flightCircle(d,x,y,r+1.5,"#f3fcff")}
 d.DrawCircle(x,y,r);flightGradient(d,x,y-r,r*2,skin.light,skin.base);d.Fill()
 // Geometric jet silhouette with a contrasting number at its center.
 if r>=21 {
  d.SetColor(flightRGB(skin.dark)); for j,p:=range [][2]float64{{0,-.83},{.21,-.48},{.23,-.16},{.74,.24},{.74,.47},{.21,.32},{.14,.62},{.32,.78},{-.32,.78},{-.14,.62},{-.21,.32},{-.74,.47},{-.74,.24},{-.23,-.16},{-.21,-.48}} {xx,yy:=x+p[0]*r,y+p[1]*r;if j==0 {d.MoveTo(xx,yy)}else{d.LineTo(xx,yy)}};d.ClosePath();d.Fill()
  flightCircle(d,x,y,r*.47,"#102c46")
  extraLabel(d,face,fmt.Sprint(i+1),x,y,"#ffffff")
 } else {d.SetFontFace(face);d.SetColor(flightRGB(skin.ink));xiangqiDrawCenteredText(d,face,fmt.Sprint(i+1),x,y)}
}

func flightDraw(b flightBoard,next gomokuStone,brand string) *gg.Context {
 if brand=="" {brand=gomokuTitle()}
 d:=gg.NewContext(flightImageWidth,flightImageHeight)
 d.SetHexColor("#162f4b");d.Clear()
 if art:=flightBackdrop();art!=nil {d.DrawImage(art,0,0)}
 flightBox(d,26,116,988,945,26,"#0a223cec")
 flightShaded(d,39,125,962,932,23,0x143e5d,0x0b243b)
 large,small:=flightFace(flightBold(),21),flightFace(flightBold(),16)
 defer large.Close();defer small.Close()
 flightMainLabels(d,b,next,large,small,brand)
 cn:=flightFace(xiangqiChineseFont(),21);defer cn.Close()
 for s:=1;s<=4;s++ {flightAirport(d,b,s,next,large,small,cn)}
 flightRunways(d)
 var movable [flightPlaneCount]bool
 if next>0 && int(next)<=b.count {for _,i:=range b.choices(next){movable[i]=true}}
 type piece struct{s,i int}
 groups:=make(map[flightSite][]piece)
 order:=make([]flightSite,0,4*flightPlaneCount)
 for s:=1;s<=b.count;s++ {for i,p:=range b.planes[s] {
  if p==0 {
   x,y:=flightHangar(s,i);flightToken(d,x,y,22,s,i,gomokuStone(s)==next&&movable[i],large)
   continue
  }
  var site flightSite
  if p<=flightHomeGate {site=flightOuter(flightTrack(gomokuStone(s),p))}else{site=flightApproach(s,p)}
  if len(groups[site])==0{order=append(order,site)}
  groups[site]=append(groups[site],piece{s,i})
 }}
 for _,site:=range order {
  list:=groups[site];cx,cy:=flightSiteCenter(site)
  for j,p:=range list {
   xx,yy,r,face:=cx,cy,23.0,large
   if site.part>=1&&site.part<=3 {r,face=15,small}
   if len(list)>1 {
    spacing:=14.0;r,face=10.5,small
    if site.part>=1&&site.part<=3 {spacing=9;r=8.5}
    dx,dy:=float64(j%2*2-1)*spacing,0.0
    if len(list)>2 {dy=float64(j/2*2-1)*spacing;if j==2{dx=0}}
    xx+=dx;yy+=dy
   }
   flightToken(d,xx,yy,r,p.s,p.i,gomokuStone(p.s)==next&&movable[p.i],face)
  }
 }
 return d
}
