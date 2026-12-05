package main

import (
 "fmt"
 "math/rand/v2"
 "strconv"
 "strings"
 "time"
)

const (
 bombStartText = "开始数字炸弹"
 bombMinPlayers = 2
 bombMaxPlayers = 6
)
var bombRanges = [...]int{10,100,1000,10000,100000,1000000}
var bombWords = chessWords{create:"数字炸弹",join:"加入数字炸弹",play:"猜数字",view:"查看数字炸弹",cancel:"取消数字炸弹",help:"数字炸弹帮助",example:"猜数字5",moveName:"猜数字"}

type bombPublic struct {
 limit, low, high, count, last, moves, answer int
 lastSide, loser gomokuStone
}
type bombTable struct {
 bombPublic
 secret int
}

func bombRangeLabel(limit int) string { return fmt.Sprintf("1–%d", limit) }
func bombRangeCommand(limit int) string { return fmt.Sprintf("数字炸弹1-%d",limit) }
func bombRangeValid(limit int) bool {
 for _, v := range bombRanges { if limit==v {return true} }
 return false
}
func bombParseRange(text string) gomokuCommand {
 s, ok := strings.CutPrefix(text,bombWords.create)
 if !ok {return gomokuCommand{}}
 s=strings.Join(strings.Fields(s),"")
 s=strings.NewReplacer("–","-","－","-","到","-").Replace(s)
 for _, limit := range bombRanges {
  end:=strconv.Itoa(limit)
  if s==end || s=="1-"+end {return gomokuCommand{kind:gomokuChooseSpec,game:numberBomb,boardSize:limit}}
 }
 return gomokuCommand{}
}
func bombParseAction(text string) gomokuCommand {
 if text==bombStartText {return gomokuCommand{kind:bombStart,game:numberBomb}}
 if args,ok:=gomokuMoveArgs(text,bombWords.play);ok {
  args=strings.TrimSpace(args)
  c:=gomokuCommand{kind:gomokuPlay,game:numberBomb}
  if args=="" {return c}
  for _,r:=range args {if r<'0'||r>'9' {return c}}
  x,err:=strconv.Atoi(args)
  c.valid,c.boardSize=err==nil,x
  return c
 }
 return gomokuCommand{}
}

func (e *gomokuEngine) handleBomb(key gomokuKey,r *gomokuRoom,now time.Time,user string,c gomokuCommand) gomokuNotice {
 t:=r.table
 b:=&t.bomb
 info:=func(s string)gomokuNotice{return gomokuNotice{game:numberBomb,text:s}}
 var side gomokuStone
 for i:=gomokuBlack;int(i)<=b.count;i++ {if t.players[i]==user {side=i;break}}
 start:=func() gomokuNotice {
  b.secret=rand.IntN(b.limit)+1
  t.turn=gomokuBlack
  t.resetTurnClock(now)
  return t.notice("机关已锁定一个数字，房主先猜。")
 }
 switch c.kind {
 case gomokuCreate,gomokuView:
  if t.running() {return t.notice("机关正在运转。")} 
  return t.notice("数字机关已设好，等候玩家入席。")
 case gomokuCancel:
  if t.running() {return info("已开局，不能取消。")}
  if side!=gomokuBlack {return info("只有房主可以取消报名。")}
  return r.finish(now,"房主已取消报名，不结算。",gomokuEmpty)
 case gomokuJoin:
  if t.running() {return info("已开局，可发送「查看数字炸弹」观战。")}
  if side!=gomokuEmpty {return info("你已报名，不用重复加入。")}
  b.count++
  t.players[b.count],t.nicknames[b.count]=user,c.nickname
  if b.count==bombMaxPlayers {return start()}
  return t.notice("有新玩家入席。房主现在可以开始，也可以继续等人。")
 case bombStart:
  if t.running() {return info("这桌已经开局。")}
  if side!=gomokuBlack {return info("只有房主可以开始。")}
  if b.count<bombMinPlayers {return info(fmt.Sprintf("至少需要 %d 人才可开始。",bombMinPlayers))}
  return start()
 case gomokuPlay:
  if !t.running() {return info("还未开局。发送「查看数字炸弹」查看报名。")}
  if side==gomokuEmpty {return info("只有本局玩家可以猜数字。")}
  if side!=t.turn {return info("还没轮到你。发送「查看数字炸弹」可看当前回合。")}
  x:=c.boardSize
  if !c.valid {return info("请发送「猜数字」加一个整数，例如「猜数字5」。")}
  if x<b.low || x>b.high {return info(fmt.Sprintf("%d 不在可猜范围 %d–%d 内，请重猜。本手不续时。",x,b.low,b.high))}
  b.last,b.lastSide,b.moves=x,side,b.moves+1
  if x==b.secret {return e.settle(key,r,now,"猜中机关数字，本局结束。",gomokuEmpty)}
  text:="猜低了，可猜下限已提高。"
  if x<b.secret {b.low=x+1} else {b.high=x-1;text="猜高了，可猜上限已降低。"}
  t.turn++
  if int(t.turn)>b.count {t.turn=gomokuBlack}
  t.stopPendingPush()
  t.resetTurnClock(now)
  return t.notice(text)
 }
 return info("发送「数字炸弹帮助」查看指令。")
}

func bombHelp(f func(string,bool)string)string {
 var opts []string
 for _, n:=range bombRanges {opts=append(opts,f(bombRangeCommand(n),false))}
 return f(bombWords.create,false)+" 开桌，房主在 3 分钟内任选一档："+strings.Join(opts,"、")+"。\n"+
  "选定后开始 3 分钟报名。"+f(bombWords.join,false)+" 报名。"+bombSignupRule(f(bombStartText,false))+"\n"+
  "按报名顺序猜数字，房主先猜。发送 "+f(bombWords.example,true)+"（空格可省）；猜低抬高下限，猜高降低上限。范围含两端，即使只剩一个数也要实际猜。\n"+
  "每手 100 秒，剩 60／40／20 秒尝试 @ 当前玩家。无效输入及 "+f(bombWords.view,false)+" 不延时。猜中或超时的人输，其余玩家均赢。\n"+
  "开局前房主可用 "+f(bombWords.cancel,false)+"。取消或解散不结算。\n"+bombPayoutRules(false)+"\n"+gomokuStatsHelp(f)
}

func bombSignupRule(start string) string {
 return fmt.Sprintf("满 %d 人自动开局；%d–%d 人时，房主可用 %s 开局。",bombMaxPlayers,bombMinPlayers,bombMaxPlayers-1,start)
}

// Returns the award per winner and the positive magnitude of the loser's deduction.
func bombPayout(count int) (win, loss int) {
 switch count {
 case 2: return chessWinZXB, chessLossZXB
 case 3: return 1000, chessLossZXB
 default: return 500, 3000 // Four through six players.
 }
}

func bombPayoutRules(markdown bool) string {
 prefix := ""
 if markdown { prefix = "> " }
 var lines []string
 for _, tier := range []struct{count int; label string}{{2,"2 人"},{3,"3 人"},{4,"4–6 人"}} {
  win,loss:=bombPayout(tier.count)
  lines=append(lines,fmt.Sprintf("%s%s：败者 −%d zxb，胜者每人 +%d zxb。",prefix,tier.label,loss,win))
 }
 return strings.Join(lines,"\n")
}

func bombFormat(n gomokuNotice, mention func(gomokuStone)string,markdown bool) string {
 b:=n.bomb
 text:=n.text
 number:=func(s string)string {if markdown {return "`"+s+"`"};return s}
 player:=func(side gomokuStone)string {return strings.TrimSpace(fmt.Sprintf("%d 号 %s",side,mention(side)))}
 switch n.stage {
 case gomokuChoosingSpec:
  return text+"\n房主："+player(gomokuBlack)
 case gomokuWaiting:
  text+=fmt.Sprintf("\n初始范围：%s　报名：%d／%d",number(bombRangeLabel(b.limit)),b.count,bombMaxPlayers)
  var players []string
  for s:=gomokuBlack;int(s)<=b.count;s++ {players=append(players,player(s))}
  text+="\n入席顺序："+strings.Join(players,"　")
  text+="\n"+bombSignupRule("「"+bombStartText+"」")+"\n"+bombPayoutRules(markdown)
 case gomokuPlaying:
  text+="\n可猜范围（含端点）："+number(fmt.Sprintf("%d–%d",b.low,b.high))
  if b.moves>0 {text+=fmt.Sprintf("\n上一猜：%d 号 → %s",b.lastSide,number(strconv.Itoa(b.last)))}
  text+="\n轮到："+player(n.next)+"\n发送「猜数字」加要猜的整数。"
 case gomokuFinished:
  if b.answer==0 {break}
  text+="\n机关数字："+number(strconv.Itoa(b.answer))
  win,loss:=bombPayout(b.count)
  for s:=gomokuBlack;int(s)<=b.count;s++ {
   if s!=b.loser {text+=fmt.Sprintf("\n胜方 %s：+%d zxb",player(s),win)}
  }
  text+=fmt.Sprintf("\n负方 %s：−%d zxb",player(b.loser),loss)
 }
 return text
}
