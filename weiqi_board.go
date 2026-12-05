package main

import (
 "fmt"
 "time"
)

const weiqiMax = 19
const (
 weiqiPassText = "围棋停一手"
 weiqiMarkText = "标死"
 weiqiConfirmText = "确认围棋结果"
 weiqiResumeText = "恢复围棋"
)

type weiqiCells [weiqiMax * weiqiMax]gomokuStone
type weiqiBoard struct {
 cells weiqiCells
 dead [weiqiMax * weiqiMax]bool
 confirmed [3]bool
 size, moves, passes int
 last int // -1 when the last action was a pass or no move has been made
 scoring bool
}

func weiqiNeighbors(i,n int) [4]int {
 a:=[4]int{-1,-1,-1,-1}
 if i%n>0 {a[0]=i-1}; if i%n<n-1 {a[1]=i+1}
 if i>=n {a[2]=i-n}; if i<n*(n-1) {a[3]=i+n}
 return a
}

// Flood a same-color chain or an empty region and record its boundary colors.
func (c *weiqiCells) region(i,n int,seen *[weiqiMax*weiqiMax]bool) ([]int,uint8) {
 color:=c[i]; seen[i]=true; nodes:=[]int{i}; var border uint8
 for k:=0;k<len(nodes);k++ {for _,j:=range weiqiNeighbors(nodes[k],n) {
  if j<0 {continue}; if c[j]!=color {border |= 1<<c[j]; continue}; if !seen[j] { seen[j]=true; nodes=append(nodes,j) }
 }}
 return nodes,border
}

func (b weiqiBoard) score() (black,white int) {
 c:=b.cells; var seen [weiqiMax*weiqiMax]bool
 for i:=0;i<b.size*b.size;i++ {if b.dead[i] {c[i]=gomokuEmpty}}
 for i:=0;i<b.size*b.size;i++ {
  switch c[i] {
  case gomokuBlack: black++
  case gomokuWhite: white++
  default:
   if seen[i] {continue}; region,border:=c.region(i,b.size,&seen)
   switch border {case 1<<gomokuBlack:black+=len(region);case 1<<gomokuWhite:white+=len(region)}
  }
 }
 return
}

func (b weiqiBoard) scoreText() string {
 black,white:=b.score()
 return fmt.Sprintf("黑方 %d，白方 %d + 7.5 = %.1f（活子 + 围空，白贴 7.5 目）。",black,white,float64(white)+7.5)
}

func (e *gomokuEngine) handleWeiqi(key gomokuKey,r *gomokuRoom,now time.Time,side gomokuStone,c gomokuCommand) gomokuNotice {
 t:=r.table; b:=&t.weiqi
 fail:=func(s string)gomokuNotice{return gomokuNotice{game:weiqiChess,text:s}}
 if b.scoring {
  switch c.kind {
  case weiqiResume:
   b.scoring=false; b.passes=0; clear(b.dead[:]); clear(b.confirmed[:]); t.resetTurnClock(now)
   return t.notice("已恢复对弈，清除数子标记和确认。")
  case weiqiMark:
   if !c.valid || !extraBounds(c.pos,b.size,b.size) {return fail(fmt.Sprintf("请用「标死 D4」，坐标必须在 %d 路棋盘内。",b.size))}
   i:=c.pos.y*b.size+c.pos.x
   if b.cells[i]==gomokuEmpty {return fail("该处没有棋子，不能标记死子。")}
   var seen [weiqiMax*weiqiMax]bool
   chain,_:=b.cells.region(i,b.size,&seen); dead:=!b.dead[i]; for _,j:=range chain {b.dead[j]=dead}; clear(b.confirmed[:]); t.idleAt=now.Add(gomokuIdleTime)
   action:="已取消死子标记"; if dead {action="已标为死子"}
   return t.notice(fmt.Sprintf("%s 所在的一块（%d 子）%s。双方需重新确认。",c.pos,len(chain),action))
  case weiqiConfirm:
   if b.confirmed[side] {return t.notice("你已确认，等待对方确认。")}
   b.confirmed[side]=true; t.idleAt=now.Add(gomokuIdleTime)
   if !b.confirmed[side.other()] {return t.notice(weiqiChess.sideName(side)+"方已确认，等待对方。")}
   black,white:=b.score(); diff:=2*(black-white)-15; winner:=gomokuBlack
   if diff<0 {diff=-diff;winner=gomokuWhite}
   return e.settle(key,r,now,fmt.Sprintf("双方已确认。%s\n%s方胜 %.1f 目。",b.scoreText(),weiqiChess.sideName(winner),float64(diff)/2),winner)
  default:return t.notice("正在数子。可标记死子、确认结果，或恢复对弈。")
  }
 }
 if c.kind!=gomokuPlay && c.kind!=weiqiPass {return fail("双方连续停一手后才进入数子。")}
 if side!=t.turn {return fail("还没轮到你。发送「查看围棋」可看当前回合。")}
 if c.kind==weiqiPass {
  b.passes++; b.moves++; b.last=-1; t.turn=side.other(); t.resetTurnClock(now)
  text:=weiqiChess.sideName(side)+"方停一手。"
  if b.passes==2 {b.scoring=true;t.deadline=time.Time{};text+="双方连续停一手，进入数子。"}
  return t.notice(text)
 }
 if !c.valid||!extraBounds(c.pos,b.size,b.size) {return fail(fmt.Sprintf("请输入合法坐标，例如「落 D4」；本局为 %d 路。",b.size))}
 i:=c.pos.y*b.size+c.pos.x; next:=b.cells
 if next[i]!=gomokuEmpty {return fail("该位置已有棋子。")}
 next[i]=side; captured:=0; var seen [weiqiMax*weiqiMax]bool
 for _,j:=range weiqiNeighbors(i,b.size) {
  if j<0||next[j]!=side.other()||seen[j] {continue}
  chain,border:=next.region(j,b.size,&seen); if border&1!=0 {continue}
  for _,k:=range chain {next[k]=gomokuEmpty};captured+=len(chain)
 }
 clear(seen[:]); _,border:=next.region(i,b.size,&seen)
 if border&1==0 {return fail("该着无气且不能提子，禁止自杀。")}
 if _,ok:=t.weiqiHistory[next];ok {return fail("该着会重现本局已有盘面，禁止全局同形。")}
 t.weiqiHistory[next]=struct{}{}; b.cells,b.last,b.passes=next,i,0;b.moves++
 t.turn=side.other(); t.resetTurnClock(now)
 text:=fmt.Sprintf("第 %d 手：%s方落在 %s。",b.moves,weiqiChess.sideName(side),c.pos)
 if captured>0 {text+=fmt.Sprintf("提 %d 子。",captured)}
 return t.notice(text)
}
