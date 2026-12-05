package main

import (
 "fmt"
 "strings"
)

func mineLegend(markdown bool) string {
 mark:=func(s string) string {
  if markdown {return "**"+s+"**"}
  return s
 }
 return "图例："+mark("青灰格")+"未翻 · "+mark("浅色空格")+"周围无雷 · "+mark("彩色数字")+"显示邻格雷数 · "+mark("红底感叹号")+"表示踩雷 · "+mark("红框")+"标记本手所选格。"
}

func mineFormat(n gomokuNotice, at func(string)string, markdown bool) string {
 side:=func(s gomokuStone) string {return gomokuSideLabel(n,s,markdown)}
 withAt:=func(s gomokuStone) string {
  label:=side(s)
  if m:=at(n.players[s]);m!="" {label+=" "+m}
  return label
 }
 text:=n.text
 if n.mine.spec.valid() {text+="\n本局："+n.mine.mode.label()+" · "+n.mine.spec.label(mineChess)+"（"+n.mine.spec.coordinates()+"）"}
 if n.players[gomokuBlack]!="" || n.players[gomokuWhite]!="" {
  text=strings.NewReplacer(gomokuBlack.name(),side(gomokuBlack),gomokuWhite.name(),side(gomokuWhite)).Replace(text)
 }
 switch n.stage {
 case gomokuWaiting:
  text+="\n房主："+withAt(gomokuBlack)
 case gomokuPlaying:
  text+="\n轮到 "+withAt(n.next)+" 翻格。"
 case gomokuFinished:
  if n.winner!=gomokuEmpty {
   text+=fmt.Sprintf("\n胜方：%s · +%d zxb\n负方：%s · −%d zxb",withAt(n.winner),chessWinZXB,withAt(n.winner.other()),chessLossZXB)
  }
 }
 if n.showBoard {
  content:=func(s string) string {if markdown {return "`"+s+"`"};return s}
  if n.mine.mode==mineDual {
   for i,b:=range n.mine.boards {
    s:=gomokuStone(i+1)
    position:="（上图）"
    if s==gomokuWhite {position="（下图）"}
    text+="\n"+side(s)+position+" "+content(fmt.Sprintf("剩余安全格：%d",n.mine.spec.safeCells()-b.opened))
    if b.hits>0 {text+=" · 已踩雷"}
    if b.moves==0 && n.stage==gomokuFinished {text+=" · 未翻格，尚未布雷"}
   }
  } else {
   b:=n.mine.boards[0]
   for s:=gomokuBlack;s<=gomokuWhite;s++ {
    text+="\n"+side(s)+" "+content(fmt.Sprintf("得分：%d 分",b.scores[s]))
   }
   text+="\n"+content(fmt.Sprintf("剩余安全格：%d",n.mine.spec.safeCells()-b.opened))+" · "+content(fmt.Sprintf("已踩雷：%d／%d",b.hits,n.mine.spec.mines()))
  }
  if n.text!="计时提醒。" {text+="\n"+mineLegend(markdown)}
  if n.mine.mode==mineDual && n.stage==gomokuFinished {text+=" 棕色圆点为结算时揭示的未踩雷位。"}
 }
 if n.signupRules {
  text+="\n"
  if markdown {text+="> "}
  text+=chessPayout
 }
 return text
}
