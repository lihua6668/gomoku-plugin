package main

import (
 "fmt"
 "os"
 "path/filepath"
 "strconv"
 "strings"

 "github.com/fogleman/gg"
 "golang.org/x/image/font/basicfont"
)

const planeModelText="飞机模型"

// A catalog shows the up orientation; the numbered reference shows all rotations.
// Both draw exclusively from public templates, never from a match or draft.
func planeDrawModel(model int)*gg.Context{
 h,cols,count:=990,3,len(planeTemplates)
 heading:="AIRPLANE MODELS 01-15"
 if planeHasModel(model){h,cols,count=690,2,4;heading=fmt.Sprintf("AIRPLANE MODEL %02d",model)}
 d:=planeCanvas(h)
 d.SetHexColor("#f4fbf2f5");d.DrawRoundedRectangle(16,16,608,float64(h-32),22);d.Fill()
 label:=func(s string,x,y float64){extraLabel(d,basicfont.Face7x13,s,x,y,"#184a41")}
 label(heading,320,45);label("Gold: nose | Teal: body | 10 cells",320,72)
 for i:=0;i<count;i++{
  id,dir:=i+1,0
  step,width,rowHeight:=20.0,198.0,173.0
  name:=fmt.Sprintf("%02d",id)
  if planeHasModel(model){id,dir=model,i;name=[4]string{"UP","RIGHT","DOWN","LEFT"}[i];step,width,rowHeight=30,280,270}
  size:=8.0*step
  left:=320-float64(cols)*width/2+float64(i%cols)*width+(width-size)/2
  top:=112+float64(i/cols)*rowHeight
  label(name,left+size/2,top-8)
  d.SetHexColor("#fafcf4");d.DrawRectangle(left,top,size,size);d.Fill()
  d.SetHexColor("#90aea7");d.SetLineWidth(1)
  for j:=0;j<=8;j++{s:=float64(j)*step;d.DrawLine(left+s,top,left+s,top+size);d.DrawLine(left,top+s,left+size,top+s)};d.Stroke()
  cells:=planeModelOffsets(id,dir)
  minX,maxX,minY,maxY:=0,0,0,0
  for _,p:=range cells{minX=min(minX,p.x);maxX=max(maxX,p.x);minY=min(minY,p.y);maxY=max(maxY,p.y)}
  for j,p:=range cells{
   x:=left+(.5+float64(p.x-minX+(7-maxX+minX)/2))*step
   y:=top+(.5+float64(p.y-minY+(7-maxY+minY)/2))*step
   planeDrawPlacedCell(d,x,y,step,"#19685b",false)
   if j==0{d.SetHexColor("#fff5c2");d.DrawCircle(x,y,step/5);d.Fill()}
  }
 }
 return d
}
func planeWriteModel(dir string,model int)(string,error){
 if err:=os.MkdirAll(dir,0700);err!=nil{return "",err}
 f,err:=os.CreateTemp(dir,"gomoku-board-*.png");if err!=nil{return "",err}
 err=planeDrawModel(model).EncodePNG(f);if closeErr:=f.Close();err==nil{err=closeErr}
 if err!=nil{_=os.Remove(f.Name());return "",err};return f.Name(),nil
}
func planeRouteModel(bee *BeeAPI,id,s string,private bool)bool{
 if len(s)>80{return false}
 a,ok:=strings.CutPrefix(s,planeModelText);if !ok{return false}
 a=strings.TrimSpace(a);model:=0
 if a!=""{a=strings.TrimSuffix(a,"号");var err error;model,err=strconv.Atoi(a);if err!=nil||!planeHasModel(model){return false}}
 planeSendModel(bee,id,model,private);return true
}
func planeSendModel(bee *BeeAPI,id string,model int,private bool){
 text:="15 种机型总览。金点是机头，青色是机身。发送「飞机模型2」可看 2 号的四种朝向。"
 if model>0{text=fmt.Sprintf("%d 号飞机 · 四向示意。金点是机头，青色是机身。",model)}
 if private{m:=planeMsg(text,planeAct(planeModelText),planeInput("看指定型号",planeModelText));m.models=model;planeSendPrivateMenu(bee,id,m,false);return}
 text=planeChess.title()+" · 飞机模型\n"+text
 if dir,err:=bee.GetAppDataDir();err==nil&&dir!=""{if path,err:=planeWriteModel(filepath.Join(dir,gomokuBoardCache),model);err==nil{defer os.Remove(path);gomokuSendPlain(bee,id,text,path,planeChess);return}}
 gomokuSendPlain(bee,id,text+"\n示意图片暂不可用。","",planeChess)
}
