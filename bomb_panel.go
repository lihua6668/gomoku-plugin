package main

import (
 "bytes"
 _ "embed"
 "fmt"
 "image"
 "image/png"
 "strings"
 "sync"
 "time"

 "github.com/fogleman/gg"
 "golang.org/x/image/font/basicfont"
)

const bombImageSize=1024

//go:embed assets/2e0be09c-d1d5-4c53-a0dd-11e2981e6add/resource.png
var bombArtPNG []byte
var bombArt=sync.OnceValue(func() *image.RGBA {
 im,err:=png.Decode(bytes.NewReader(bombArtPNG));if err!=nil{return nil}
 d:=gg.NewContext(bombImageSize,bombImageSize)
 d.SetHexColor("#3a100e");d.Clear();d.DrawImage(im,0,0)
 return d.Image().(*image.RGBA)
})

func bombButtonRows(n gomokuNotice,cmd func(string,string,bool,...string)Button)[][]Button {
 switch n.stage {
 case gomokuChoosingSpec:
  rows:=make([][]Button,3)
  for i,limit:=range bombRanges {rows[i/3]=append(rows[i/3],cmd(bombRangeLabel(limit),bombRangeCommand(limit),true,n.players[1]))}
  rows[2]=[]Button{cmd("取消选档",bombWords.cancel,true,n.players[1])}
  return rows
 case gomokuWaiting:
  row:=[]Button{cmd("报名",bombWords.join,true)}
  if n.bomb.count>=bombMinPlayers {row=append(row,cmd("开始",bombStartText,true,n.players[1]))}
  row=append(row,cmd("取消报名",bombWords.cancel,true,n.players[1]))
  return [][]Button{row}
 case gomokuPlaying:
  return [][]Button{{cmd("猜数字",bombWords.play+" ",false,n.players[n.next]),cmd("看进度",bombWords.view,true)}}
 }
 return nil
}

func bombCmdLine(bee *BeeAPI,n gomokuNotice)string {
 link:=func(label,data string,input bool)string{return gomokuInline(bee,label,n.lobbyCommand(data),input)}
 if n.signupReminder {
  var items []string
  if n.signupCanJoin {items=append(items,link("报名",bombWords.join,false))}
  if n.signupStart!="" {items=append(items,link("开始",n.signupStart,false))}
  return strings.Join(items,"　")
 }
 switch n.stage {
 case gomokuChoosingSpec:
  var a []string
  for _,limit:=range bombRanges {a=append(a,link(bombRangeLabel(limit),bombRangeCommand(limit),false))}
  return strings.Join(a[:3],"　")+"\n\n"+strings.Join(a[3:],"　")+"\n\n"+link("取消选档",bombWords.cancel,false)
 case gomokuWaiting:
  line:=link("报名",bombWords.join,false)
  if n.bomb.count>=bombMinPlayers {line+="　"+link("开始",bombStartText,false)}
  return line+"　"+link("取消报名",bombWords.cancel,false)
 case gomokuPlaying:
  return link("猜数字",bombWords.play+" ",true)+"　"+link("看进度",bombWords.view,false)
 }
 return ""
}

func bombDraw(n gomokuNotice)*gg.Context {
 d:=gg.NewContext(bombImageSize,bombImageSize)
 d.SetHexColor("#3a100e");d.Clear()
 if im:=bombArt();im!=nil {d.DrawImage(im,0,0)}
 panel:=func(x,y,w,h float64) {
  d.DrawRoundedRectangle(x,y,w,h,23)
  d.SetHexColor("#220c0bf2");d.FillPreserve()
  d.SetHexColor("#be8949");d.SetLineWidth(2);d.Stroke()
 }
 small:=flightFace(flightBold(),32); large:=flightFace(flightBold(),80)
 title:=flightFace(xiangqiChineseFont(),37); cn:=flightFace(xiangqiChineseFont(),32)
 defer small.Close();defer large.Close();defer title.Close();defer cn.Close()
 label:=func(chinese,english string,x,y float64,c string){
  if cn==basicfont.Face7x13 {extraLabel(d,small,english,x,y,c)} else {extraLabel(d,cn,chinese,x,y,c)}
 }
 panel(95,37,834,69)
 brand:=n.brand;if brand==""{brand=gomokuTitle()}
 if title==basicfont.Face7x13 {extraLabel(d,small,"NUMBER LOCK",512,72,"#ffe2a5")} else {gomokuDrawTitle(d,title,brand+" · 数字炸弹",512,72,774,"#ffe2a5")}
 panel(63,558,898,398)
 gold,cream:="#e7b86d","#fff3d1"
 b:=n.bomb
 sec:=int((time.Until(n.deadline)+time.Second-1)/time.Second);if n.deadline.IsZero()||sec<0{sec=0}
 switch n.stage {
 case gomokuChoosingSpec:
  label("选择初始范围","SELECT RANGE",512,610,gold)
  for i,v:=range bombRanges {
   x,y:=224+288*float64(i%3),704+102*float64(i/3)
   flightBox(d,x-129,y-37,258,74,15,"#682721")
   extraLabel(d,small,bombRangeLabel(v),x,y,cream)
  }
  label(fmt.Sprintf("选档剩余 %d 秒",sec),fmt.Sprintf("%ds LEFT",sec),512,903,gold)
 case gomokuWaiting:
  label("初始范围 · 正在报名","INITIAL RANGE / SIGNUP",512,621,gold)
  extraLabel(d,large,bombRangeLabel(b.limit),512,734,cream)
  for i:=0;i<bombMaxPlayers;i++ {c:="#573228";if i<b.count{c="#e7b86d"};flightCircle(d,512+36*(float64(i)-float64(bombMaxPlayers-1)/2),820,11,c)}
  label(fmt.Sprintf("已报名 %d／%d 人 · 剩余 %d 秒",b.count,bombMaxPlayers,sec),fmt.Sprintf("%d / %d    |    %ds LEFT",b.count,bombMaxPlayers,sec),512,888,gold)
 case gomokuPlaying:
  label("当前可猜范围 · 含端点","CURRENT RANGE",512,614,gold)
  gomokuDrawTitle(d,large,fmt.Sprintf("%d – %d",b.low,b.high),512,718,815,cream)
  const x,w=122.0,780.0
  flightBox(d,x,786,w,16,8,"#623832")
  left:=x+w*float64(b.low-1)/float64(b.limit)
  right:=x+w*float64(b.high)/float64(b.limit)
  width:=max(10,right-left)
  flightBox(d,min(left,x+w-width),786,width,16,min(8,width/2),gold)
  past,pastEN:="上一猜：无","LAST: --"
  if b.moves>0 {past=fmt.Sprintf("上一猜：%d 号 → %d",b.lastSide,b.last);pastEN=fmt.Sprintf("LAST: #%d / %d",b.lastSide,b.last)}
  label(past,pastEN,512,852,cream)
  label(fmt.Sprintf("轮到 %d 号 · 剩余 %d 秒",n.next,sec),fmt.Sprintf("TURN #%d   |   %ds LEFT",n.next,sec),512,909,gold)
 case gomokuFinished:
  if b.answer==0 {label("本桌已解散 · 不结算","TABLE CLOSED",512,750,gold);break}
  label("机关数字揭晓","NUMBER REVEALED",512,623,gold)
  extraLabel(d,large,fmt.Sprint(b.answer),512,745,cream)
  label(fmt.Sprintf("%d 号落败 · 其余玩家获胜",b.loser),fmt.Sprintf("PLAYER #%d LOSES",b.loser),512,875,gold)
 }
 return d
}
