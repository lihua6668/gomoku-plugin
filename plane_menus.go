package main

import (
 "fmt"
 "os"
 "path/filepath"
 "strings"
)

type planeAction struct{label,data string; input bool}
type planeMenu struct{text string; actions []planeAction; board *planePlacement; models int; contest bool}
func planeAct(data string)planeAction{return planeAction{data,data,false}}
func planeInput(label,data string)planeAction{return planeAction{label,data+" ",true}}
func planeSizeActions(prefix string)[]planeAction{
 var out []planeAction
 for _,size:=range boardSpecs{for _,n:=range []int{2,3}{out=append(out,planeAction{fmt.Sprintf("%s · %d 架",size.dimensions(),n),fmt.Sprintf("%s%d-%d",prefix,size,n),false})}}
 return out
}
func planeActionRows(actions []planeAction,only string)[][]Button{
 var rows [][]Button
 for i,a:=range actions {if i%3==0{rows=append(rows,nil)};b:=Button{Label:a.label,Data:a.data,Style:1,Type:2,Permission:2,Enter:!a.input,UnsupportTips:"请手动发送指令"};if only!=""{b.Permission=0;b.UserIDs=[]string{only}};j:=len(rows)-1;rows[j]=append(rows[j],b)}
 return rows
}
func planeActionLine(bee *BeeAPI,a []planeAction)string{
 var lines []string
 for _,x:=range a{lines=append(lines,gomokuInline(bee,x.label,x.data,x.input))};return strings.Join(lines,"　")
}
func planeSendPrivateMenu(bee *BeeAPI,id string,m planeMenu,active bool){
 title:=planeChess.title()
 if m.contest {title=planeMatchChess.title()}
 plain:=title+"\n"+m.text
 for _,a:=range m.actions{plain+="\n「"+strings.TrimSpace(a.data)+"」";if a.input{plain+="（填写参数）"}}
 md:="## "+gomokuTitleEscape.Replace(title)+"\n\n"+strings.ReplaceAll(gomokuTitleEscape.Replace(m.text),"\n","\n\n")
 var path string
 buildImage:=func(){
  if path!=""||m.board==nil&&m.models<0{return}
  if dir,err:=bee.GetAppDataDir();err==nil&&dir!=""{
   dir=filepath.Join(dir,gomokuBoardCache)
   if m.board!=nil{path,_=planeWritePrivate(dir,*m.board)}else{path,_=planeWriteModel(dir,m.models)}
  }
 }
 withCMD:=func()string{
  if line:=planeActionLine(bee,m.actions);line!="" {return md+"\n\n"+line}
  return md
 }
 defer func(){if path!=""{_ = os.Remove(path)}}()
 var keyboard string
 if len(m.actions)>0 { keyboard,_=BuildKeyboard("",planeActionRows(m.actions,"")) }
 content:=md
 if keyboard=="" {content=withCMD()}
 res,err:=bee.SendFriendMarkdownEx(id,content,keyboard,active,false)
 status:=gomokuInterpretReceipt(res,err)
 if status==gomokuRejectedFormat&&keyboard!=""&&!gomokuMarkdownUnavailable(res){res,err=bee.SendFriendMarkdownEx(id,withCMD(),"",active,false);status=gomokuInterpretReceipt(res,err)}
 target:=bee.Friend(id)
 if status==gomokuRejectedFormat {if active{_,_=target.SendActiveText(plain)}else{buildImage();if path!=""{_,_=target.SendImage(plain,path);return};_,_=target.SendText(plain)}}
 if !active&&status==gomokuDelivered&&(m.board!=nil||m.models>=0){buildImage()}
 if !active&&status==gomokuDelivered&&path!=""{_,_=target.SendImage("",path)}
 if status==gomokuUnconfirmed{gomoku.log("plane_private_menu_delivery_unconfirmed_no_retry")}
}
func planeMatchActionsIf(n gomokuNotice)[]planeAction{if n.game!=planeMatchChess{return nil};return planeMatchActions(n)}
func planeMatchActions(n gomokuNotice)[]planeAction{
 w:=planeMatchWords
 switch n.stage{
 case gomokuChoosingSpec:
  var a []planeAction
  switch n.matchPhase{
  case matchPickSpec:a=planeSizeActions(matchSpec)
  case matchPickClock:for _,s:=range []int{60,100,200,300}{a=append(a,planeAction{fmt.Sprintf("%d 秒",s),fmt.Sprintf("%s%d",matchClock,s),false})}
  case matchPickMode:for _,m:=range []string{"主持","随机","对战"}{a=append(a,planeAction{m+"模式",matchMode+m,false})}
  };return append(a,planeAct(w.cancel))
 case gomokuWaiting:
  if n.players[2]!=""{return []planeAction{planeAct(matchStart),planeAct(w.cancel),planeAct(w.view)}}
  return []planeAction{planeAct(w.join),planeAct(w.cancel),planeAct(w.view)}
 case gomokuDeploy:
  if n.matchPrepareReminder{return []planeAction{planeAct(w.view)}}
  return []planeAction{planeAct(w.view),planeAct(w.cancel)}
 }
 return nil
}
func planeMatchFormat(n gomokuNotice,at func(string)string,markdown bool)string{
 if n.stage!=gomokuWaiting&&n.stage!=gomokuChoosingSpec&&n.stage!=gomokuDeploy{return planeFormat(n,at,markdown)}
 if n.matchPrepareReminder { return planeMatchPrepareText(n, at, markdown) }
 text:=n.text
 if n.plane.spec.valid(){text+=fmt.Sprintf("\n%s · 每人 %d 架",n.plane.spec.dimensions(),n.plane.capacity())}
 if n.matchSeconds>0{text+=fmt.Sprintf(" · 每手 %d 秒",n.matchSeconds)};if n.matchMode!=""{text+=" · "+n.matchMode+"模式"}
 if n.matchHost!=""{if m:=at(n.matchHost);m!=""{text+="\n主持人："+m}}
 for s:=gomokuBlack;s<=gomokuWhite;s++{if n.players[s]!=""{text+="\n"+gomokuSideLabel(n,s,markdown);if m:=at(n.players[s]);m!=""{text+=" "+m};if n.stage==gomokuDeploy&&n.matchMode=="对战"{text+=fmt.Sprintf(" · 已摆 %d／%d 架",n.plane.count[s],n.plane.capacity())}}}
 if n.signupRules{prefix:="\n";if markdown{prefix+=" > "};text+=prefix+chessPayout}
 if !markdown{for _,a:=range planeMatchActions(n){text+="\n「"+strings.TrimSpace(a.data)+"」"}}
 return text
}
