package main

import (
 "context"
 "fmt"
 "strings"
 "time"
)

// Used only after Bee explicitly rejects an overlong message. Try the full report first.
const gomokuDetailSegmentTarget = 1900

var gomokuDetailCommands = [2][2]string{
 {gomokuTodayDetailText,gomokuTodayText},
 {gomokuYesterdayDetailText,gomokuYesterdayText},
}

func gomokuDetailKeyboard() string {
 rows:=make([][]Button,len(gomokuDetailCommands))
 for i,row:=range gomokuDetailCommands {
  for _,cmd:=range row {rows[i]=append(rows[i],Button{Label:cmd,Data:cmd,Style:1,Type:2,Permission:2,Enter:true})}
 }
 keyboard,err:=BuildKeyboard("",rows)
 if err!=nil {gomoku.log("detail_keyboard_build_failed");return ""}
 return keyboard
}

func gomokuDetailGameName(kind chessKind) string {
 switch kind {
 case drinkChallenge: return "饮酒挑战"
 case marketChess: return marketName
 default: return kind.words().create
 }
}

type gomokuDetailBlock struct { rich, simple, plain string }

func gomokuDetailText(markdown,plain string) gomokuDetailBlock {
 return gomokuDetailBlock{rich:markdown,simple:markdown,plain:plain}
}

type gomokuDetailPlayerLine struct { avatar, mention, name string }

func gomokuDetailBlockForRound(title string, r gomokuRound, players map[string]gomokuDetailPlayerLine) gomokuDetailBlock {
 var rich,simple,plain strings.Builder
 bold:="**"+title+"**"
 rich.WriteString(bold);simple.WriteString(bold);plain.WriteString(title)
 for _,p:=range r.Players {
  display:=players[p.ID]
  line:=display.mention+"："+gomokuSignedZXB(p.ZXB)
  rich.WriteString("\n\n"+display.avatar+line)
  simple.WriteString("\n\n"+line)
  plain.WriteString("\n"+display.name+"："+gomokuSignedZXB(p.ZXB))
 }
 return gomokuDetailBlock{rich.String(),simple.String(),plain.String()}
}

func gomokuDetailBlocks(bee *BeeAPI,ctx context.Context,robot,date string,report gomokuDetailReport,err error) []gomokuDetailBlock {
 text:=func(s string)gomokuDetailBlock{return gomokuDetailText(s,s)}
 if err!=nil {return []gomokuDetailBlock{text("明细暂不可用，请稍后再试。")}}
 var byGame [int(numberBomb)+1][]gomokuRound
 var advancedMarket, legacyMarket []gomokuRound
 players:=make(map[string]gomokuDetailPlayerLine,len(report.profiles))
 var first,last time.Time
 for _,r:=range report.rounds {
  if ctx.Err()!=nil{return nil}
  if first.IsZero() || r.Started.Before(first) {first=r.Started}
  if r.Ended.After(last) {last=r.Ended}
  switch {
  case r.Game == marketChess && r.MarketAdvanced == nil:
   legacyMarket = append(legacyMarket, r)
  case r.Game == marketChess && r.MarketAdvanced != nil && *r.MarketAdvanced:
   advancedMarket = append(advancedMarket, r)
  default:
   byGame[r.Game] = append(byGame[r.Game], r)
  }
  for _,p:=range r.Players {
   if _,ok:=players[p.ID];ok{continue}
   profile:=report.profiles[p.ID]
   name:=gomokuCleanNickname(profile.Nickname)
   mention:=""
   if !profile.Departed {mention=gomokuQQMarkdownAt(p.ID)}
   if name=="" && mention=="" {name=gomokuLookupNickname(bee,p.ID)}
   if name=="" {name=fmt.Sprintf("玩家 %d",len(players)+1)}
   if mention=="" {mention=gomokuTitleEscape.Replace(name)}
   url:=gomokuCachedAvatar(bee,robot,p.ID)
   avatar:=""
   if url!="" {avatar="![#24px #24px]("+url+")"}
   players[p.ID]=gomokuDetailPlayerLine{avatar:avatar,mention:mention,name:name}
  }
 }
 summary:=fmt.Sprintf("时间：%s（北京时间），共 0 局，0 人参与",date)
 if len(report.rounds)>0 {
  format:=func(t time.Time,layout string)string{return t.In(gomokuBeijing).Format(layout)}
  endLayout:="15:04:05";if gomokuStatsDay(first)!=gomokuStatsDay(last){endLayout="2006-01-02 15:04:05"}
  summary=fmt.Sprintf("时间：%s–%s（北京时间），共 %d 局，%d 人参与",format(first,"2006-01-02 15:04:05"),format(last,endLayout),len(report.rounds),len(players))
 }
 blocks:=[]gomokuDetailBlock{text(summary)}
 if report.missing {
  blocks=append(blocks,text("旧版部分对局仅有汇总统计，没有逐局记录；上述局数和人数仅统计本次列出的明细。"))
 }
 var empty []string
 appendGame := func(name string, rounds []gomokuRound, listEmpty bool) {
  if len(rounds) == 0 && listEmpty {
   empty = append(empty, name)
  }
  for i, r := range rounds {
   blocks = append(blocks, gomokuDetailBlockForRound(fmt.Sprintf("%s%d", name, i+1), r, players))
  }
 }
 for _, kind := range chessKinds {
  appendGame(gomokuDetailGameName(kind), byGame[kind], true)
  if kind == marketChess {
   appendGame(marketAdvancedName, advancedMarket, true)
   appendGame("大富翁（旧版未标注模式）", legacyMarket, false)
  }
 }
 if len(empty)>0 {
  label:="没有对局";if report.missing {label="没有明细记录（旧版对局无法判定）"}
  listing:=strings.Join(empty,"、")
  blocks=append(blocks,gomokuDetailText("**"+label+"**："+listing,label+"："+listing))
 }
 return blocks
}

// Preserve complete rounds and their order; only the sender calls this after a length rejection.
func gomokuDetailSegments(blocks []gomokuDetailBlock) [][]gomokuDetailBlock {
 if len(blocks)<2 {return nil}
 var segments [][]gomokuDetailBlock
 start,used:=0,0
 for i,b:=range blocks {
  size:=2+max(len(b.rich),len(b.simple),len(b.plain))
  if i>start && used+size>gomokuDetailSegmentTarget {
   segments=append(segments,blocks[start:i])
   start,used=i,0
  }
  used+=size
 }
 if start==0 {
  mid:=len(blocks)/2 // The actual limit was lower than our estimate.
  return [][]gomokuDetailBlock{blocks[:mid],blocks[mid:]}
 }
 return append(segments,blocks[start:])
}

func gomokuDetailTooLong(result string,err error)bool {
 if err!=nil{return false}
 switch strings.ToLower(strings.TrimRight(strings.TrimSpace(result),"。.!！")) {
 case "消息内容过长","内容过长","消息过长","消息长度超限","消息长度超出限制","markdown内容过长","markdown 内容过长","message content is too long","message content too long","content too long": return true
 }
 return false
}

func gomokuSendDailyDetail(bee *BeeAPI,key gomokuKey,yesterday bool) {
 date,report,ctx,err:=gomoku.dailyDetail(key,yesterday)
 if ctx==nil || ctx.Err()!=nil {return}
 heading:=gomokuTodayDetailText;if yesterday {heading=gomokuYesterdayDetailText}
 blocks:=gomokuDetailBlocks(bee,ctx,key.robot,date,report,err)
 if len(blocks)==0 || ctx.Err()!=nil {return}
 keyboard:=gomokuDetailKeyboard()
 plainNav:="崇仁坊明细 · 崇仁坊统计 · 昨日明细 · 昨日统计"
 var cmdNav string
 nav:=func()string {
  if cmdNav=="" {
   var lines []string
   for _,row:=range gomokuDetailCommands {
    lines=append(lines,gomokuInline(bee,row[0],row[0],false)+"　"+gomokuInline(bee,row[1],row[1],false))
   }
   cmdNav=strings.Join(lines,"\n\n")
  }
  return cmdNav
 }
 var send func([]gomokuDetailBlock,bool,bool)
 send=func(parts []gomokuDetailBlock,first,last bool) {
  if ctx.Err()!=nil {return}
  k:="";if last{k=keyboard}
  render:=func(simple bool)string {
   var b strings.Builder
   if first {b.WriteString("## "+heading)}
   for _,part:=range parts {
    if b.Len()>0 {b.WriteString("\n\n")}
    if simple {b.WriteString(part.simple)} else {b.WriteString(part.rich)}
   }
   return b.String()
  }
  split:=func()bool {
   segments:=gomokuDetailSegments(parts)
   for i,segment:=range segments {
    send(segment,first && i==0,last && i==len(segments)-1)
   }
   return len(segments)>0
  }
  sendMD:=func(body,k string)(string,error){
   if ctx.Err()!=nil{return "",ctx.Err()}
   return bee.SendGroupMarkdownEx(key.group,body,k,false)
  }
  body:=render(false)
  if last && k=="" {body+="\n\n"+nav()}
  result,err:=sendMD(body,k)
  status:=gomokuInterpretReceipt(result,err)
  if gomokuDetailTooLong(result,err) && split(){return}
  if (status==gomokuRejectedFormat && !gomokuMarkdownUnavailable(result)) || gomokuDetailTooLong(result,err) {
   simple:=render(true)
   if last {simple+="\n\n"+nav()}
   if k!="" || simple!=body {
    result,err=sendMD(simple,"")
    status=gomokuInterpretReceipt(result,err)
    if gomokuDetailTooLong(result,err) && split(){return}
   }
  }
  if ctx.Err()!=nil {return}
  if status==gomokuRejectedFormat || gomokuDetailTooLong(result,err) {
   var plain strings.Builder
   if first {plain.WriteString(heading)}
   for _,part:=range parts {
    if plain.Len()>0 {plain.WriteString("\n\n")}
    plain.WriteString(part.plain)
   }
   if last {plain.WriteString("\n\n可手输："+plainNav)}
   result,err=bee.Group(key.group).SendText(plain.String())
   if gomokuDetailTooLong(result,err) && split(){return}
   status=gomokuInterpretReceipt(result,err)
  }
  if status!=gomokuDelivered {gomoku.log("detail_delivery_unconfirmed_no_retry")}
 }
 send(blocks,true,true)
}
