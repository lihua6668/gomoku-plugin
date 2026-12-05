package main

import (
 "fmt"
 "strings"
)

func extraWords(g chessKind) chessWords {
 switch g {
 case ticChess:return chessWords{"井字棋","加入井字棋","落","查看井字棋","取消井字棋","井字棋认输","井字棋帮助","落 A1","落1a","落子","坐标 A–C、1–3。"}
 case militaryChess:return chessWords{"军棋","加入军棋","走","查看军棋","取消军棋","军棋认输","军棋帮助","翻 A1","走 A1 A2","操作","坐标 A–E、1–12，翻一格或走两格坐标。"}
 case westernChess:return chessWords{"国际象棋","加入国际象棋","走","查看国际象棋","取消国际象棋","国际象棋认输","国际象棋帮助","走 E2 E4","走E7E8N","走棋","坐标 A–H、1–8；升变可加 Q/R/B/N，省略则升后。"}
 default:return chessWords{"飞行棋","加入飞行棋","飞","查看飞行棋","取消飞行棋","","飞行棋帮助","飞 2","飞2","操作",fmt.Sprintf("飞机编号 1–%d。",flightPlaneCount)}
 }
}
const westernDrawText = "国际象棋判和"
func extraCommand(s string) gomokuCommand {
 c:=gomokuCommand{game:flightChess}
 switch s {
 case flightStartText:c.kind=flightStart;return c
 case flightRollText:c.kind=flightRoll;return c
 case flightResumeText:c.kind=flightResume;return c
 }
 if args,ok:=gomokuMoveArgs(s,"飞");ok {
  arg:=strings.TrimSpace(args);c.kind=flightMove
  if len(arg)==1&&arg[0]>='1'&&arg[0]<'1'+flightPlaneCount{c.valid=true;c.pos.x=int(arg[0]-'1')};return c
 }
 if args,ok:=gomokuMoveArgs(s,"落");ok{return gomokuCommand{kind:gomokuPlay,game:ticChess,shared:true,args:args}}
 if args,ok:=gomokuMoveArgs(s,"翻");ok {c=gomokuParseMove(ticChess,args);c.kind,c.game,c.args=militaryFlip,militaryChess,args;c.pos,c.valid=gomokuParsePoint(strings.TrimSpace(args));c.valid=c.valid&&extraBounds(c.pos,5,12);return c}
 if args,ok:=strings.CutPrefix(s,westernDrawText);ok&&(args==""||strings.HasPrefix(args," ")||strings.HasPrefix(args,"\t")) {args=strings.TrimSpace(args);c=gomokuParseMove(westernChess,args);c.kind,c.args=westernDraw,args;return c}
 return gomokuCommand{}
}
func extraHelp(g chessKind,f func(string,bool)string)string {
 w:=g.words();text:=f(w.create,false)+" 开桌；"+f(w.join,false)+" 加入。报名限时 3 分钟。\n"
 text+=f(w.view,false)+" 查看棋桌；开局前房主可用 "+f(w.cancel,false)+" 取消。\n"
 if g==flightChess {
  text+="满四人自动开局；有 2–3 人时，房主可用 "+f(flightStartText,false)+"。报名剩 60、40、20 秒时，若已有 2–3 人但未开局，会尝试在本群 @ 房主；提醒不延长报名。\n"
  text+="轮到你时用 "+f(flightRollText,false)+"，再用 "+f(w.example,true)+" 选飞机。每人三架，编号 1–3。掷到 5 或 6 可起飞，也可让在途飞机走对应点数；只有掷到 6 才能再掷。落同色格可跳 4 格，落在同色直线捷径的入口可飞越 12 格；只在落点撞回对手。绕过外圈后从本色转入箭头进入中央终点航道；超过终点按剩余点数折返。\n每回合 100 秒，剩 60、40、20 秒提醒，超时持续托管；用 "+f(flightResumeText,false)+" 恢复手动。三架飞机全部抵达才取得名次。\n四人局前两名产生即结束：第一 +2000、第二 +1000、其余各 −2000 zxb；二、三人局首名产生即结束：第一 +2000、其余各 −2000 zxb。\n"
 }else{
  text+="两人自动开局；房主先行。走棋示例："+f(w.example,true)+"、"+f(w.alternateExample,true)+"。"+w.coordHelp+" 空格可省，坐标不分大小写、可数字在前。\n"
  switch g {
  case ticChess:text+="房主执 X，横、竖或斜三连胜，满盘无胜者和棋。\n"
  case militaryChess:text+="先翻出的棋确定阵营。只能移动自己的明棋，暗棋只能翻；行营内不可被吃，总部内不可移出。铁路上普通子走直线，工兵可转弯。工兵可排雷，炸弹与目标同归于尽；夺旗或对方无合法行动即胜。\n"
  case westernChess:text+="房主执白。支持易位、吃过路兵、升变、将死、逼和及常见子力不足判和。三次重复或五十回合可用 "+f(westernDrawText,false)+" 申请，也可在后面附拟走的着法。五次重复或七十五回合自动和棋。\n"
  }
  text+=f(w.resign,false)+" 认输。"+chessClockHelp+"\n"+chessPayout+"\n"
 }
 return text+gomokuStatsHelp(f)
}
func flightFormat(n gomokuNotice,text string,mention func(gomokuStone)string)string{
 b:=n.flight
 switch n.stage {
 case gomokuWaiting:return text+fmt.Sprintf("\n报名 %d/4 人。房主：%s",b.count,mention(1))
 case gomokuPlaying:
  text+="\n轮到"+flightColors[n.next]+"方"
  if b.auto[n.next]{text+="（托管）"}else if m:=mention(n.next);m!=""{text+="："+m}
  if b.dice!=0{var ids []string;for _,i:=range b.choices(n.next){ids=append(ids,fmt.Sprint(i+1))};text+=fmt.Sprintf("\n骰子：%d；可选择 %s 号飞机。",b.dice,strings.Join(ids,"、"))}else if b.lastDice!=0{text+=fmt.Sprintf("\n上一骰：%d；当前待掷骰。",b.lastDice)}else{text+="\n当前待掷骰。"}
  for i:=1;i<=b.count;i++{if b.rank[i]>0{text+=fmt.Sprintf("\n%s方：第 %d 名",flightColors[i],b.rank[i])}else if b.auto[i]{text+="\n"+flightColors[i]+"方托管中"}}
 case gomokuFinished:
  if b.ranks==0{return text};p:=b.payouts()
  for _,rank:=range [...]int{1,2,0}{for i:=1;i<=b.count;i++{if b.rank[i]!=rank{continue};label:="未取得名次";if rank>0{label=fmt.Sprintf("第 %d 名",rank)};text+=fmt.Sprintf("\n%s方%s（%s）：%s zxb",flightColors[i],mention(gomokuStone(i)),label,gomokuSignedZXB(p[i]))}}
 }
 return text
}
