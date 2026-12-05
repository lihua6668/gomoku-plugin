package main

import (
 "fmt"
 "strings"
 "time"
)

const planePrivateView = "飞机头布阵"
const planePrivateReset = "重摆飞机头"
const planePlaceVerb = "布阵"

var planeWords = chessWords{"飞机头", "加入飞机头", "攻击", "查看飞机头", "取消飞机头", "飞机头认输", "飞机头帮助", "攻击D5", "攻击5d", "攻击", "请输入攻击坐标，例如「攻击D5」或「攻击5d」（A–O、1–15）。"}

const planeCellCount = 10

func planeRotateOffset(p gomokuPoint, dir int) gomokuPoint {
 for j := 0; j < dir; j++ { p.x, p.y = -p.y, p.x }
 return p
}

type planeMark uint8
const (
 planeUnknown planeMark = iota
 planeMiss
 planeBody
 planeHead
)
type planeGrid [largeBoard][largeBoard]planeMark

type planePlacement struct {
 spec boardSpec
 cells planeGrid
 count, limit uint8
 pieces [3]planePiece
}

// Live notices carry guesses only; settle adds the answers to the finished notice.
type planePublic struct {
 spec boardSpec
 guesses [3]planeGrid // indexed by the side whose board was attacked
 answer [3]planeGrid
 revealed bool
 count, down [3]uint8
 last gomokuPoint
 lastTarget gomokuStone
 moves int
 limit uint8
 match bool
}
type planeGame struct {
 fleet [3]planePlacement
 public planePublic
 deploying bool
}

func (b *planePlacement) addModel(head gomokuPoint, dir, model int) string {
 if !b.spec.valid() || !b.spec.contains(head) || dir<0 || dir>3 || !planeHasModel(model) {return "请检查规格、机型、机头坐标和朝向。"}
 if b.count >= b.capacity() || int(b.count)>=len(b.pieces) {return fmt.Sprintf("%d 架已摆好。",b.capacity())}
 var cells [planeCellCount]gomokuPoint
 for i,d := range planeModelOffsets(model,dir) {
  p:=gomokuPoint{head.x+d.x,head.y+d.y}
  if !b.spec.contains(p) {return "飞机会越界，请换机头坐标或朝向。"}
  if b.cells[p.y][p.x]!=planeUnknown {return "飞机会与已摆的飞机重叠，请换个位置。"}
  cells[i]=p
 }
 for i,p:=range cells {
  mark:=planeBody
  if i==0 {mark=planeHead}
  b.cells[p.y][p.x]=mark
 }
 b.pieces[b.count]=planePiece{head.x,head.y,dir,model}
 b.count++
 return ""
}

func planeLegend(markdown bool) string {
 label:=func(s string)string {if markdown {return "**"+s+"**"}; return s}
 return label("白格")+"：落空 · "+label("蓝格")+"：命中机身 · "+label("红格")+"：击落机头 · "+label("红框")+"：最新一手"
}

func planeHelp(f func(string,bool)string, markdown bool) string {
 return "群里发 "+f(planeWords.create,false)+"，3 分钟内由发起人选 "+f(compactBoard.command(planeChess),false)+"（"+compactBoard.label(planeChess)+"）或 "+f(largeBoard.command(planeChess),false)+"（"+largeBoard.label(planeChess)+"）。选定才开桌，另一位点挑战或发 "+f(planeWords.join,false)+"。报名限 3 分钟。\n"+
  "挑战后机器人先私聊提醒。请在 3 分钟内分别私聊摆满本局规定的架数：如 "+f("布阵E3上",true)+" 或 "+f("布阵3e上",true)+"。10×10："+compactBoard.coordinates()+"；15×15："+largeBoard.coordinates()+"。空格可省，大小写不限，数字字母可互换。方向为上、右、下、左。每架占 10 格，不重叠、不越界。\n"+
  "私聊发「"+planePrivateView+"」看自己的布阵；布阵阶段可用「"+planePrivateReset+"」。若没收到私聊，先主动私聊机器人发「"+planePrivateView+"」；群里不要发送布阵坐标。布阵超时解散，不结算。\n"+
  "双方摆好后，房主先在群里发 "+f(planeWords.example,true)+"，之后轮流猜。对战中只公开已猜格，正式结算后揭晓双方布阵。先击落对方全部飞机的人获胜。重复猜无效、不延时。\n"+planeLegend(markdown)+"\n"+
  "群里发 "+f(planeModelText,false)+" 看 15 种模型，发 "+f("飞机模型2",false)+" 看单个机型的四向示意。布阵可用 "+f("布阵2/E3上",true)+" 选 2 号，不写型号默认 1 号。示意不显示机位、不影响计时。\n"+
  f(planeWords.view,false)+" 看盘，"+f(planeWords.cancel,false)+" 可由房主在报名或布阵时取消，正式对战后可用 "+f(planeWords.resign,false)+"。每回合 100 秒，剩 60、40、20 秒尝试提醒；超时判负。\n"+chessPayout+"。\n"+gomokuStatsHelp(f)
}

func (e *gomokuEngine) handlePlane(key gomokuKey,r *gomokuRoom,now time.Time,user string,c gomokuCommand) gomokuNotice {
 t:=r.table
 b:=&t.plane
 var side gomokuStone
 for s:=gomokuBlack;s<=gomokuWhite;s++ {if t.players[s]==user {side=s;break}}
 fail:=func(text string)gomokuNotice{return gomokuNotice{game:t.game,text:text}}
 switch c.kind {
 case gomokuCreate, gomokuView:
  if b.deploying {return t.notice("正在秘密布阵，请在私聊操作。")}
  if t.running() {if b.public.moves>0 {return t.notice("当前战况，仅显示双方已猜的格子。")} ; return t.notice("双方已就位，房主先猜。")}
  return t.notice("正在等待另一位挑战。")
 case gomokuJoin:
  if side!=0 {return fail("你已在这桌，不能重复报名。")}
  if t.running() {return fail("本桌已有两位玩家。发送「查看飞机头」观战。")}
  t.players[gomokuWhite],t.turn=user,gomokuBlack
  b.deploying=true
  t.deadline=now.Add(gomokuJoinTime)
  n:=t.notice("挑战成功！双方各在自己的棋盘秘密布阵。")
  n.planeInvite=true
  return n
 case gomokuCancel:
  if side!=gomokuBlack {return fail("只有房主可以取消报名或布阵。")}
  if t.running() && !b.deploying {return fail("正式对战后不能取消，可发「飞机头认输」。")}
  return r.finish(now,"房主已取消飞机头，不结算。",0)
 case gomokuPlay,gomokuResign:
  if side==0 {return fail("只有本局玩家可以攻击或认输。")}
  if !t.running() {return fail("还在等待另一位挑战。")}
  if b.deploying {return fail(fmt.Sprintf("双方各摆满 %d 架飞机后才开始对战。请在私聊布阵。",b.public.capacity()))}
  if c.kind==gomokuResign {return e.settle(key,r,now,planeSideName(side)+"认输。",side.other())}
  w:=t.game.words()
  if t.turn!=side {return fail("还没轮到你。发送「"+w.view+"」看当前回合。")}
  if !c.valid || !b.public.spec.contains(c.pos) {return fail("本局坐标为 "+b.public.spec.coordinates()+"，例如「"+w.example+"」或「"+w.alternateExample+"」。")}
  target,p:=side.other(),c.pos
  guessed:=&b.public.guesses[target][p.y][p.x]
  if *guessed!=planeUnknown {return fail("这个坐标已猜过，请换一格；计时不变。")}
  mark:=b.fleet[target].cells[p.y][p.x]
  result:="落空"
  switch mark {
  case planeHead: b.public.down[target]++;result="击落机头"
  case planeBody: result="命中机身"
  default: mark=planeMiss
  }
  *guessed=mark
  b.public.moves++
  b.public.last,b.public.lastTarget=p,target
  text:=fmt.Sprintf("第 %d 手：%s 攻击 %s，%s！",b.public.moves,planeSideName(side),p,result)
  if b.public.down[target]==b.public.capacity() {return e.settle(key,r,now,text+"已击落对方全部飞机。",side)}
  t.turn=target
  t.resetTurnClock(now)
  return t.notice(text)
 }
 return fail("请发送「飞机头帮助」查看指令。")
}

func planeFormat(n gomokuNotice, at func(string)string, markdown bool) string {
 side:=func(s gomokuStone) string {return gomokuSideLabel(n,s,markdown)}
 withAt:=func(s gomokuStone) string {
  label:=side(s)
  if m:=at(n.players[s]);m!="" {label+=" "+m}
  return label
 }
 text:=n.text
 if n.plane.spec.valid() {text+=fmt.Sprintf("\n本局规格：%s · 每人 %d 架（%s）",n.plane.spec.dimensions(),n.plane.capacity(),n.plane.spec.coordinates())}
 if n.matchSeconds>0 {text+=fmt.Sprintf("\n%s模式 · 每手 %d 秒",n.matchMode,n.matchSeconds)}
 if n.players[gomokuBlack]!="" || n.players[gomokuWhite]!="" {
  text=strings.NewReplacer(planeSideName(gomokuBlack),side(gomokuBlack),planeSideName(gomokuWhite),side(gomokuWhite)).Replace(text)
 }
 switch n.stage {
 case gomokuWaiting:
  text+="\n房主："+withAt(gomokuBlack)
 case gomokuDeploy:
  for s:=gomokuBlack;s<=gomokuWhite;s++ {
   text+=fmt.Sprintf("\n%s · 已摆 %d／%d 架",withAt(s),n.plane.count[s],n.plane.capacity())
  }
 case gomokuPlaying:
  text+="\n轮到 "+withAt(n.next)+" 攻击。"
 case gomokuFinished:
  if n.winner!=gomokuEmpty {
   text+=fmt.Sprintf("\n胜方：%s\n负方：%s",withAt(n.winner),withAt(n.winner.other()))
  }
 }
 // The start push and reminders have no attached board, but still show both fleets.
 if n.stage==gomokuPlaying || n.stage==gomokuFinished && n.showBoard {
  for s:=gomokuBlack;s<=gomokuWhite;s++ {
   remaining:=fmt.Sprintf("剩余：%d／%d 架",n.plane.capacity()-n.plane.down[s],n.plane.capacity())
   if markdown {remaining="`"+remaining+"`"}
   panel:="上盘"
   if s==gomokuWhite {panel="下盘"}
   text+="\n"+side(s)+" · "+panel+" "+remaining
   if n.plane.revealed {
    var heads []string
    for y, row := range n.plane.answer[s] {
     for x, mark := range row {
      if mark == planeHead {heads=append(heads,(gomokuPoint{x,y}).String())}
     }
    }
    positions:=strings.Join(heads,"、")
    if markdown {positions="`"+positions+"`"}
    text+=" · 机头："+positions
   }
  }
 }
 if n.showBoard && n.text!="计时提醒。" {text+="\n"+planeLegend(markdown)}
 if n.plane.revealed {
  if markdown {text+="\n**阵营色底**：未被命中的机位 · **实心圆**：未被击落的机头"} else {text+="\n阵营色底：未被命中的机位 · 实心圆：未被击落的机头"}
 }
 if n.signupRules {
  text+="\n"
  if markdown {text+="> "}
  text+=chessPayout
 }
 return text
}

func planePrivateCommand(message string) (verb,args string,ok bool) {
 if len(message)>160 {return "","",false}
 s:=strings.TrimSpace(message)
 switch s {
 case planePrivateView,planeWords.view,planePrivateReset: return s,"",true
 }
 if tail,found:=strings.CutPrefix(s,planePlaceVerb);found {
  if _,_,_,valid:=planePlaceArgs(tail);valid{return planePlaceVerb,tail,true}
 }
 args,ok=gomokuMoveArgs(s,planePlaceVerb)
 return planePlaceVerb,args,ok
}

func planeParsePlacement(args string)(gomokuPoint,int,bool){
 s:=strings.Join(strings.Fields(args),"")
 for dir,d:=range [...]string{"上","右","下","左"} {
  if coord,ok:=strings.CutSuffix(s,d);ok {p,ok:=gomokuParsePoint(coord);return p,dir,ok}
 }
 return gomokuPoint{},0,false
}
