package main

import "strings"

var weiqiWords = chessWords{"围棋","加入围棋","落","查看围棋","取消围棋","围棋认输","围棋帮助","落 D4","落4d","落子","坐标为 A–S（含 I）、1–19，小盘按对应路数缩小。"}

func weiqiCommand(s string) gomokuCommand {
 c:=gomokuCommand{game:weiqiChess}
 switch s {
 case "围棋19路":c.kind,c.boardSize=gomokuCreate,19
 case "围棋13路":c.kind,c.boardSize=gomokuCreate,13
 case "围棋9路":c.kind,c.boardSize=gomokuCreate,9
 case weiqiPassText:c.kind=weiqiPass
 case weiqiConfirmText:c.kind=weiqiConfirm
 case weiqiResumeText:c.kind=weiqiResume
 default:
  if args,ok:=gomokuMoveArgs(s,weiqiMarkText);ok { c.kind=weiqiMark;c.pos,c.valid=chessParsePoint(strings.TrimSpace(args),weiqiMax) }
 }
 return c
}

func weiqiHelp(f func(string,bool)string) string {
 w:=weiqiWords
 return f(w.create,false)+" 或 "+f("围棋19路",false)+" 开 19 路；也可用 "+f("围棋9路",false)+" 或 "+f("围棋13路",false)+"。数子期间仍占用本群的对局位置。\n"+
 f(w.join,false)+" 加入，房主执黑先行。"+f(w.view,false)+" 看盘；房主可在开局前用 "+f(w.cancel,false)+" 取消。\n"+
 "落子示例："+f(w.example,true)+" 或 "+f(w.alternateExample,true)+"。"+w.coordHelp+" 空格可省，字母不分大小写。支持提子，禁止自杀和重现任一既有盘面。\n"+
 "双方连续 "+f(weiqiPassText,false)+" 后进入数子。用 "+f("标死 D4",true)+" 切换整块死子；修改后双方须重新确认。中国数子法，白贴 7.5 目。双方都发 "+f(weiqiConfirmText,false)+" 才结算；未达成一致可用 "+f(weiqiResumeText,false)+"。数子暂停单手钟，10 分钟无操作弃局。\n"+
 f(w.resign,false)+" 可认输。"+chessClockHelp+"\n"+chessPayout+"\n"+gomokuStatsHelp(f)
}
