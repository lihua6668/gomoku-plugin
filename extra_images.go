package main

import (
 "fmt"
 "os"
 "path/filepath"
 "sync"

 "github.com/fogleman/gg"
 "golang.org/x/image/font"
 "golang.org/x/image/font/basicfont"
 "golang.org/x/image/font/opentype"
 "golang.org/x/image/font/sfnt"
)

func extraCanvas() *gg.Context { d:=gg.NewContext(700,700);d.SetHexColor("#192b38");d.Clear();return d }
func extraTile(d *gg.Context,x,y,w,h float64,c string){d.SetHexColor(c);d.DrawRectangle(x,y,w,h);d.Fill()}
func extraLabel(d *gg.Context,f font.Face,s string,x,y float64,c string){d.SetFontFace(f);d.SetHexColor(c);xiangqiDrawCenteredText(d,f,s,x,y)}
func extraAxes(d *gg.Context,w,h int,left,top,dx,dy float64){for x:=0;x<w;x++{extraLabel(d,basicfont.Face7x13,string(rune('A'+x)),left+(float64(x)+.5)*dx,top-16,"#ffffff")};for y:=0;y<h;y++{extraLabel(d,basicfont.Face7x13,fmt.Sprint(h-y),left-18,top+(float64(y)+.5)*dy,"#ffffff")}}
func ticDraw(b ticBoard)*gg.Context{
 d:=extraCanvas();extraAxes(d,3,3,65,65,190,190)
 for y,row:=range b.cells{for x,s:=range row{xx,yy:=65+float64(x)*190,65+float64(2-y)*190;c:="#edf0e8";if b.moves>0&&b.last==(gomokuPoint{x,y}){c="#ffe08f"};extraTile(d,xx+3,yy+3,184,184,c);cx,cy:=xx+95,yy+95;d.SetLineWidth(15);d.SetLineCapRound();switch s{case gomokuBlack:d.SetHexColor("#bd3842");d.DrawLine(cx-45,cy-45,cx+45,cy+45);d.DrawLine(cx+45,cy-45,cx-45,cy+45);d.Stroke();case gomokuWhite:d.SetHexColor("#237482");d.DrawCircle(cx,cy,58);d.Stroke()}}};return d
}
var westernFont = sync.OnceValue(func()*opentype.Font{
 for _,name:=range []string{"seguisym.ttf","seguiemj.ttf","arial.ttf"}{data,err:=os.ReadFile(filepath.Join(os.Getenv("WINDIR"),"Fonts",name));if err!=nil{continue};f,err:=opentype.Parse(data);if err!=nil{continue};var buf sfnt.Buffer;ok:=true;for r:='♔';r<='♟';r++{i,e:=f.GlyphIndex(&buf,r);if e!=nil||i==0{ok=false;break}};if ok{return f}}
 return nil
})
func westernDrawBoard(b westernBoard)*gg.Context{
 d:=extraCanvas();extraAxes(d,8,8,46,46,76,76)
 var f font.Face=basicfont.Face7x13;var symbol bool
 if tf:=westernFont();tf!=nil{if face,e:=xiangqiFontFace(tf,62);e==nil{f=face;symbol=true;defer face.Close()}}
 for i,p:=range b.cells{x,y:=i%8,i/8;xx,yy:=46+float64(x)*76,46+float64(7-y)*76;c:="#efe1c4";if (x+y)%2==0{c="#a48164"};if i==b.last{c="#e4b655"};extraTile(d,xx,yy,76,76,c);if p==0{continue};cx,cy:=xx+38,yy+38
  s:=string(" PNBRQK"[xiangqiAbs(int(p))]);if symbol{glyphs:=[]rune(" ♙♘♗♖♕♔");if p<0{glyphs=[]rune(" ♟♞♝♜♛♚")};s=string(glyphs[xiangqiAbs(int(p))])};ink:="#fffaf0";outline:="#493722";if p<0{ink="#18212b";outline="#f0dcb9"};for _,o:=range [][2]float64{{-1,0},{1,0},{0,-1},{0,1}}{extraLabel(d,f,s,cx+o[0],cy+o[1],outline)};extraLabel(d,f,s,cx,cy,ink)
 };return d
}
func militaryDraw(b militaryBoard)*gg.Context{
 d:=extraCanvas();extraAxes(d,5,12,60,48,116,50)
 var f font.Face=basicfont.Face7x13; chinese:=false
 if tf:=xiangqiChineseFont();tf!=nil{if face,e:=xiangqiFontFace(tf,20);e==nil{f=face;chinese=true;defer face.Close()}}
 center:=func(p gomokuPoint)(float64,float64){return 118+float64(p.x)*116,73+float64(11-p.y)*50}
 for y,row:=range b.cells{for x:=range row{p:=gomokuPoint{x,y};cx,cy:=center(p);c:="#d8d8bd";if militaryCamp(p){c="#adcb91"};if militaryHQ(p){c="#e2c676"};extraTile(d,cx-57,cy-24,114,48,c)}}
 for y:=0;y<12;y++{for x:=0;x<5;x++{p:=gomokuPoint{x,y};cx,cy:=center(p);for _,q:=range []gomokuPoint{{x+1,y},{x,y+1}}{if militaryRail(p,q){zx,zy:=center(q);d.SetHexColor("#6b765e");d.SetLineWidth(3);d.DrawLine(cx,cy,zx,zy);d.Stroke()}}}}
 for y,row:=range b.cells{for x,p:=range row{if p.role==0{continue};pos:=gomokuPoint{x,y};cx,cy:=center(pos);c,s:="#394c62","?";if p.open&&p.role>0{c="#b2474a";if p.color==2{c="#276c89"};s=militaryNames[p.role];if !chinese{s=[]string{"","Flag","Mine","Bomb","Eng","Plt","Coy","Btn","Reg","Bde","Div","Army","Cmd"}[p.role]}};d.SetHexColor(c);d.DrawRoundedRectangle(cx-42,cy-18,84,36,6);d.Fill();if b.moves>0&&pos==b.last{d.SetHexColor("#ffe076");d.SetLineWidth(3);d.DrawRoundedRectangle(cx-43,cy-19,86,38,6);d.Stroke()};extraLabel(d,f,s,cx,cy,"#ffffff")}}
 return d
}
