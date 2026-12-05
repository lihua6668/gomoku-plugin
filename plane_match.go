package main

import (
 "fmt"
 "strconv"
 "strings"
 "time"
)

const matchOpen="飞机头比赛版"
const matchEnable="开启飞机头比赛版"
const matchDisable="关闭飞机头比赛版"
const matchStart="开始飞机头比赛"
const matchSpec="比赛规格"
const matchClock="比赛时限"
const matchMode="比赛模式"
var planeMatchWords=chessWords{matchOpen,"加入飞机头比赛","比赛翻","查看飞机头比赛","取消飞机头比赛","飞机头比赛认输","飞机头比赛帮助","比赛翻D5","比赛翻5d","翻格","请输入本局棋盘内的坐标。"}
type planeMatchPhase uint8
const (
 matchPickSpec planeMatchPhase=iota+1
 matchPickClock
 matchPickMode
 matchSignup
 matchPrepare
 matchPlay
)
type planeMatchState struct {
 host string
 phase planeMatchPhase
 seconds int
 mode string
 prepareWarned uint8
}
func isPlaneGame(g chessKind)bool{return g==planeChess || g==planeMatchChess}
func planeMatchHelp(f func(string,bool)string)string{
 w:=planeMatchWords
 return "本群启用崇仁坊后，主人发送 "+f(matchEnable,false)+" 开启比赛版（单独关闭比赛版不打断已开比赛）。主持人、超管或主人用 "+f(w.create,false)+" 选规格、每手时限和模式；两人报名后由主持人开始，主持人不参赛。\n主持模式：主持人私聊给两人分配不同题；随机模式：系统现场生成两张不同棋盘；对战模式：两位玩家私聊互相布阵出题。\n报名第一位先猜；群发 "+f(w.example,true)+" 或「攻击D5」，先击落目标盘全部机头获胜，单手超时判负。无效翻格、查看、看模型不延时。结算前仅显示猜过的格子。\n"+f(w.view,false)+"　"+f(w.cancel,false)+"　"+f(w.resign,false)+"\n"+chessPayout
}

func planeParseSize(s string)(boardSpec,uint8,bool){
 s=strings.ToLower(strings.Join(strings.Fields(s),""));s=strings.NewReplacer("×","x","*","x","/","-","架","").Replace(s)
 for _,size:=range boardSpecs{for _,n:=range []uint8{2,3}{
  if s==fmt.Sprintf("%d-%d",size,n)||s==fmt.Sprintf("%dx%d-%d",size,size,n)||s==fmt.Sprintf("%d%d",size,n){return size,n,true}
 }}
 return 0,0,false
}
func planeGroupVerb(s string)(string,string){
 w:=planeMatchWords
 switch s {
 case matchOpen,matchEnable,matchDisable,matchStart,w.join,w.view,w.cancel,w.resign,w.help:return s,""
 case "查看飞机头比赛版","加入飞机头比赛版","取消飞机头比赛版","开始飞机头比赛版":return strings.TrimSuffix(s,"版"),""
 case "飞机头比赛版帮助":return w.help,""
 }
 for _,p:=range []string{matchSpec,matchClock,matchMode,w.play}{if a,ok:=strings.CutPrefix(s,p);ok{return p,strings.TrimSpace(a)}}
 return "",""
}

func planeRouteGroup(bee *BeeAPI,group,user,text string,received time.Time)(int,bool){
 base,lobbyID:=gomokuSplitLobbyCommand(text)
 verb,arg:=planeGroupVerb(base)
 if verb=="" && lobbyID!="" && strings.Contains(base,"比赛") {
  if mentioned, cleaned, err:=bee.ParseMention(text); err==nil && mentioned {
   base,lobbyID=gomokuSplitLobbyCommand(strings.TrimSpace(cleaned))
   if lobbyID=="" {return 0,false}
   verb,arg=planeGroupVerb(base)
  }
 }
 if lobbyID!="" && verb!=planeMatchWords.join && verb!=planeMatchWords.cancel && verb!=matchStart && verb!=matchSpec && verb!=matchClock && verb!=matchMode {return 0,false}
 if verb==""{return 0,false}
 if !gomokuValidOwnerID(group)||strings.Contains(group,"|")||!gomokuValidOwnerID(user){return MessageContinue,true}
 w:=planeMatchWords
 if verb==w.help || verb=="飞机头比赛版帮助" {gomokuSendHelp(bee,group,planeMatchChess,false);return MessageIntercept,true}
 robot:=gomokuRobotID(bee);if !gomokuValidOwnerID(robot)||robot==""{return MessageContinue,true}
 key:=gomokuKey{robot,group,planeMatchChess}
 gomoku.refreshSavedPush(bee,robot)
 n,invite,handled:=gomoku.handleMatchGroup(key,user,verb,arg,lobbyID,bee)
 if !handled{return MessageContinue,true}
 if invite {planeMatchInvites(bee,key,&n)}
 gomokuReplyGroup(bee,key,n,&gomokuReplyTiming{start:received})
 return MessageIntercept,true
}
func(e *gomokuEngine) handleMatchGroup(key gomokuKey,user,verb,arg,lobbyID string,bee *BeeAPI)(gomokuNotice,bool,bool){
 auth:=gomokuPushAuth{}
 if gomokuQQID(key.group) && (verb==matchStart || verb==matchMode || verb==planeMatchWords.join || verb==planeMatchWords.view){auth=gomokuReadPushAuth(bee)}
 nickname:=""
 if verb==planeMatchWords.join { nickname=gomokuLookupNickname(bee,user) }
 e.mu.Lock();defer e.mu.Unlock()
 if e.groupPushContext(key)==nil{return gomokuNotice{},false,false}
 fail:=func(s string)gomokuNotice{return gomokuNotice{game:planeMatchChess,text:s}}
 if verb==matchEnable || verb==matchDisable {
  if !planeIsOwner(user){return gomokuNotice{},false,false}
  on:=verb==matchEnable
  if err:=e.planeSetFlag(key.robot,"groups",key.group,on);err!=nil{return fail("比赛设置未保存，请检查插件数据目录。"),false,true}
  if on{return fail("本群已开启。主持人可发送「飞机头比赛版」开桌。"),false,true}
  return fail("本群已关闭新开赛，已开比赛可继续。"),false,true
 }
 if verb==matchOpen {
  if !e.planeFlag(key.robot,"groups",key.group) || !e.planeCanHost(key.robot,user){return gomokuNotice{},false,false}
 }
 p,ok:=gomokuParsePoint(strings.Join(strings.Fields(arg),""))
 var n gomokuNotice
 if !e.changeTables(key,func(){n=e.handleMatchLocked(key,user,verb,gomokuCommand{pos:p,valid:ok,args:arg,lobbyID:lobbyID,nickname:nickname},time.Now(),auth)}){return fail(gomokuSaveErrorText),false,true}
 return n,n.planeInvite,true
}
func(e *gomokuEngine) planeCanHost(robot,user string)bool{return planeIsSuper(user)||e.planeFlag(robot,"hosts",user)}
func(e *gomokuEngine) handleMatchLocked(key gomokuKey,user,verb string,c gomokuCommand,now time.Time,auth gomokuPushAuth)(result gomokuNotice){
 w:=planeMatchWords
 fail:=func(s string)gomokuNotice{return gomokuNotice{game:planeMatchChess,text:s}}
 if e.rooms==nil{return fail("棋局插件尚未启用。")}
 r:=e.rooms[key]; if r!=nil{e.advance(key,r,now)}
 if !e.lobbyMatches(key,c.lobbyID){return gomokuLobbyStale(key.game)}
 if r==nil||r.table==nil{
  if verb!=matchOpen{
   if r!=nil&&(verb==w.view||verb==w.play||verb==w.resign){if n:=r.recent(now);n.text!=""{n.text="最近一桌："+n.text;return n}}
   return fail("本群没有进行中的飞机头比赛。")
  }
  if n,occupied:=e.occupiedByOther(key,now);occupied{return n}
  if r==nil{r=&gomokuRoom{};e.rooms[key]=r}
  r.table=&gomokuTable{game:planeMatchChess,deadline:now.Add(gomokuJoinTime),lobbyID:gomokuNewLobbyID(),match:planeMatchState{host:user,phase:matchPickSpec}}
  r.table.plane.public.match=true
  return r.table.notice("请主持人选择比赛规格。")
 }
 t:=r.table;m:=&t.match;b:=&t.plane
 if auth.valid() { t.pushAuth=auth }
 wasRunning:=t.running()
 defer func(){if r.table==t && !wasRunning && t.running(){e.claimGroup(key,t,now,&result)}}()
 host:=m.host==user
 if verb==w.view||verb==matchOpen{
  texts:=map[planeMatchPhase]string{matchPickSpec:"请主持人选择比赛规格。",matchPickClock:"请主持人选择每手翻格时限。",matchPickMode:"请主持人选择比赛模式。",matchSignup:"等待两位玩家报名并由主持人开始。",matchPrepare:"正在秘密配题或布阵。",matchPlay:"当前战况。"}
  return t.notice(texts[m.phase])
 }
 if verb==w.cancel {
  if !host{return fail("只有开桌主持人可以取消。")};if m.phase==matchPlay{return fail("比赛已开始，玩家可发送「"+w.resign+"」。")}
  return r.finish(now,"主持人已取消比赛，不结算。",0)
 }
 switch verb{
 case matchSpec,matchClock,matchMode,matchStart:
  if !host||!e.planeCanHost(key.robot,user){return fail("只有仍有主持权限的开桌人可操作。")}
 case w.join:
  if m.phase!=matchSignup{return fail("当前阶段不接受报名。")};if host{return fail("主持人不能加入自己主持的比赛。")}
  if user==t.players[1]||user==t.players[2]{return fail("你已报名。")}
  if t.players[1]==""{t.players[1],t.nicknames[1]=user,c.nickname;return t.notice("第一位玩家已报名，等待第二位。")}
  if t.players[2]==""{t.players[2],t.nicknames[2]=user,c.nickname;return t.notice("两位玩家已到齐，请主持人开始比赛。")}
  return fail("报名已满。")
 case w.play,w.resign:
  if m.phase!=matchPlay{return fail("双方目标盘就绪后才可翻格或认输。")}
  c.kind=gomokuPlay;if verb==w.resign{c.kind=gomokuResign}
  return e.handlePlane(key,r,now,user,c)
 }
 switch verb{
 case matchSpec:
  if m.phase!=matchPickSpec{return fail("当前不在选规格阶段。")};spec,count,ok:=planeParseSize(c.args);if !ok{return t.notice("请选择 10×10 或 15×15，各有 2／3 架选项。")}
  b.public.spec,b.public.limit=spec,count
  for _,i:=range []int{1,2}{b.fleet[i]=planePlacement{spec:spec,limit:count}}
  m.phase=matchPickClock;return t.notice("规格已选，请选每手翻格时限。")
 case matchClock:
  if m.phase!=matchPickClock{return fail("当前不在选时限阶段。")}
  raw:=strings.TrimSpace(strings.TrimSuffix(strings.TrimSuffix(strings.ToLower(c.args),"秒"),"s"))
  sec,_:=strconv.Atoi(raw);if sec!=60&&sec!=100&&sec!=200&&sec!=300{return t.notice("请选择 60／100／200／300 秒。")}
  m.seconds=sec;m.phase=matchPickMode;return t.notice("时限已选，请选择比赛模式。")
 case matchMode:
  if m.phase!=matchPickMode{return fail("当前不在选模式阶段。")}
  mode:=strings.TrimSpace(strings.TrimSuffix(c.args,"模式"));if mode!="主持"&&mode!="随机"&&mode!="对战"{return t.notice("请选择主持／随机／对战模式。")}
  m.mode=mode;m.phase=matchSignup;t.deadline=now.Add(gomokuJoinTime)
  n:=t.notice("开放报名，限两位玩家。报名第一位先猜。");n.signupRules=true;return n
 case matchStart:
  if m.phase!=matchSignup||t.players[2]==""{return fail("报名满两位后才可开始。")}
  t.turn=gomokuBlack
  if m.mode=="随机"{
   b.fleet[1]=planeGenerate(b.public.spec,b.public.limit,planeGrid{})
   b.fleet[2]=planeGenerate(b.public.spec,b.public.limit,b.fleet[1].cells)
   if !planeMatchReady(t){return r.finish(now,"系统未能生成两张不同的合法棋盘，本场解散，不结算。",0)}
   return planeStartMatch(t,now)
  }
  m.phase=matchPrepare;b.deploying=true;t.deadline=now.Add(gomokuJoinTime)
  n:=t.notice("请在 3 分钟内完成私聊准备。不要在群里发机位。")
  n.planeInvite=true;return n
 }
 return fail("发送「飞机头比赛帮助」查看操作。")
}
func planeMatchReady(t *gomokuTable)bool{
 b:=&t.plane
 return b.fleet[1].count==b.public.capacity()&&b.fleet[2].count==b.public.capacity()&&(t.match.mode=="对战"||b.fleet[1].cells!=b.fleet[2].cells)
}
func planeStartMatch(t *gomokuTable,now time.Time)gomokuNotice{
 t.stopPendingPush() // Drop preparation reminders before queuing the start notice.
 for s:=gomokuBlack;s<=gomokuWhite;s++ {t.plane.public.count[s]=t.plane.fleet[s].count}
 t.match.phase=matchPlay;t.plane.deploying=false;t.resetTurnClock(now)
 return t.notice("目标盘均已就绪！青方先翻，可发「比赛翻D5」。")
}
func planeMatchInvites(bee *BeeAPI,key gomokuKey,n *gomokuNotice){
 verb:="比赛布阵";ids:=[]string{n.players[1],n.players[2]}
 if n.matchMode=="主持"{verb="比赛配题";ids=[]string{n.matchHost}}
 n.text+="\n若未收到提醒，请主动私聊机器人发送「"+verb+"」。"
 for _,id:=range ids{
  if !gomoku.planeInviteCurrent(key,*n){return}
  data:=verb+" "+key.group+"|"
  m:=planeMsg("请在私聊发送「"+data+"」完成本群准备。",planeAction{verb,data,false})
  m.contest=true
  planeSendPrivateMenu(bee,id,m,true)
 }
}

