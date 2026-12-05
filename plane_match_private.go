package main

import (
 "fmt"
 "strconv"
 "strings"
 "time"
)

const planeRights="飞机头权限"
const planeEdit="飞机头出题"
const planeEditSize="出题规格"
const planeEditPlace="出题布阵"
const planeEditSubmit="提交飞机头题"
const planeEditReset="重摆飞机头题"
const planeAudit="飞机头审核"
const planeLibrary="飞机头题库"
const planeAuditView="预览飞机头题"
const planeApprove="通过飞机头题"
const planeReject="驳回飞机头题"
const planeDelete="删除飞机头题"
const matchAssign="比赛配题"
const matchPick="比赛选题"
const matchRandom="比赛随机题"
const matchDeploy="比赛布阵"
const matchReset="比赛重摆"

var planeRoleOps=[]string{"添加飞机头主持人","删除飞机头主持人","添加飞机头出题人","删除飞机头出题人"}
type planeDraftKey struct{robot,user string}
type planeDraft struct{ board planePlacement; expires time.Time }
func planeMsg(s string,a ...planeAction)planeMenu{return planeMenu{text:s,actions:a,models:-1}}

func planeRoutePrivate(bee *BeeAPI,user,s string)bool{
 if len(s)>512{return false}
 var verb,arg string
 for _,p:=range append([]string{planeRights,planeEdit,planeEditSize,planeEditPlace,planeEditSubmit,planeEditReset,planeAuditView,planeApprove,planeReject,planeDelete,planeAudit,planeLibrary,matchAssign,matchPick,matchRandom,matchDeploy,matchReset},planeRoleOps...){
  if a,ok:=strings.CutPrefix(s,p);ok{verb,arg=p,strings.TrimSpace(a);break}
 }
 if verb==""{return false}
 robot:=gomokuRobotID(bee)
 if robot==""||!gomokuValidOwnerID(robot)||!gomokuValidOwnerID(user){planeSendPrivateMenu(bee,user,planeMsg("未能确认当前私聊身份。"),false);return true}
 if verb==matchAssign||verb==matchPick||verb==matchRandom||verb==matchDeploy||verb==matchReset{gomoku.refreshSavedPush(bee,robot)}
 m:=gomoku.planePrivateRoute(robot,user,verb,arg)
 m.contest=true
 planeSendPrivateMenu(bee,user,m,false)
 return true
}

func(e *gomokuEngine) planePrivateRoute(robot,user,verb,arg string)planeMenu{
 e.mu.Lock();defer e.mu.Unlock()
 if e.rooms==nil{return planeMsg("插件尚未启用。")}
 now:=time.Now()
 super:=planeIsSuper(user)
 author:=super||e.planeFlag(robot,"authors",user)
 host:=super||e.planeFlag(robot,"hosts",user)
 switch verb{
 case planeRights:
  var actions []planeAction
  var roles, sections []string
  if host {
   roles=append(roles,"主持人")
   sections=append(sections,"【主持人】\n群内：主人开启崇仁坊和比赛版后，发「飞机头比赛版」开桌，按按钮选规格、时限和模式。两人到齐后，由开桌主持人发「开始飞机头比赛」。开赛前可用「取消飞机头比赛」。\n私聊：主持模式点底部配题按钮，为两位玩家分别选不同的题。可手输「比赛选题12」选入库题，或「比赛随机题」由系统生成。随机和对战模式不用主持人配题。")
   actions=append(actions,planeAct(matchAssign))
  }
  if author {
   roles=append(roles,"出题人")
   sections=append(sections,"【出题人】\n私聊：从底部进入出题菜单，按按钮选规格，例如「出题规格10-2」。发「出题布阵2/E3上」放置 2 号机型；不写型号默认 1 号。可用「飞机模型」看总览、「重摆飞机头题」清空草稿。摆满后先预览，再发「提交飞机头题」等待审核。")
   actions=append(actions,planeAct(planeEdit))
  }
  if super {
   roles=append([]string{"超级管理员"},roles...)
   sections=append(sections,"【超级管理员】\n私聊：可增删主持人和出题人，点击对应按钮后填写 服务器显示的实际发送者 ID。审核与题库入口在底部；打开题目后可预览、命名通过、驳回或删除。可审核自己提交的题。")
   for _,op:=range planeRoleOps{actions=append(actions,planeInput(op,op))}
   actions=append(actions,planeAct(planeAudit),planeAct(planeLibrary))
  }
  if len(roles)==0{return planeMsg("你没有飞机头比赛管理权限。")}
  return planeMsg("你的权限："+strings.Join(roles,"、")+"。\n"+strings.Join(sections,"\n"),actions...)
 case matchAssign,matchPick,matchRandom:
  if !host{return planeMsg("仅开桌主持人可为本场比赛配题。")};return e.planeMatchPrivateLocked(robot,user,verb,arg,now,true)
 case matchDeploy,matchReset:
  return e.planeMatchPrivateLocked(robot,user,verb,arg,now,false)
 case planeEdit,planeEditSize,planeEditPlace,planeEditReset,planeEditSubmit:
  if !author{return planeMsg("仅出题人、超管或主人可出题。")};return e.planeEditLocked(robot,user,verb,arg,now)
 case planeAudit,planeLibrary,planeAuditView,planeApprove,planeReject,planeDelete:
  if !super{return planeMsg("仅超管或主人可审核和管理题库。")};return e.planeAuditLocked(robot,verb,arg)
 }
 for i,op:=range planeRoleOps{if verb==op{
  if !super{return planeMsg("仅超管或主人可增删权限。")}
  if arg==""||!gomokuValidOwnerID(arg){return planeMsg("请填写 服务器显示的实际发送者 ID，中间不能有空格。",planeInput(op,op))}
  kind:="hosts";if i>=2{kind="authors"}
  if e.planeSetFlag(robot,kind,arg,i%2==0)!=nil{return planeMsg("保存失败，权限未修改。")}
  return planeMsg("权限已更新，仅作用于当前机器人。",planeAct(planeRights))
 }}
 return planeMsg("未识别操作。")
}

func planePlaceArgs(arg string)(gomokuPoint,int,int,bool){
 s:=strings.Join(strings.Fields(arg),"");model:=1
 for _,sep:=range []string{"/","号"}{if a,b,ok:=strings.Cut(s,sep);ok{var err error;model,err=strconv.Atoi(a);if err!=nil||!planeHasModel(model){return gomokuPoint{},0,0,false};s=b;break}}
 p,d,ok:=planeParsePlacement(s);return p,d,model,ok
}
func(e *gomokuEngine) planeEditLocked(robot,user,verb,arg string,now time.Time)planeMenu{
 key:=planeDraftKey{robot,user};d:=e.planeDrafts[key]
 if !now.Before(d.expires){delete(e.planeDrafts,key);d=planeDraft{}}
 if verb==planeEditSize{
  if d.board.spec.valid(){return planeMsg("已有草稿，先用「重摆飞机头题」放弃草稿，再选新规格。",planeAct(planeEdit),planeAct(planeEditReset))}
  spec,count,ok:=planeParseSize(arg);if !ok{return planeMsg("请选择题目规格。",planeSizeActions(planeEditSize)...)}
  d=planeDraft{planePlacement{spec:spec,limit:count},now.Add(30*time.Minute)}
  if e.planeDrafts==nil{e.planeDrafts=make(map[planeDraftKey]planeDraft)};e.planeDrafts[key]=d
  m:=planeMsg(fmt.Sprintf("已选择 %s · %d 架。下图为 15 种飞机模型。逐架用「出题布阵2/E3上」放置 2 号机；不写型号默认 1 号。",spec.dimensions(),count),planeInput("布阵：填型号/机头方向",planeEditPlace),planeAct(planeEdit),planeAct(planeModelText));m.models=0;return m
 }
 if !d.board.spec.valid(){return planeMsg("请先选择出题规格。",planeSizeActions(planeEditSize)...)}
 text:="题目预览。逐架可选不同机型，例如「出题布阵2/E3上」或「出题布阵2号3e上」。"
 switch verb{
 case planeEditPlace:
  p,dir,model,ok:=planePlaceArgs(arg)
  if !ok{text="请输入机型 1–15、机头坐标和方向，例如「出题布阵2/E3上」。"}else if msg:=d.board.addModel(p,dir,model);msg!=""{text=msg}else{e.planeDrafts[key]=d;text=fmt.Sprintf("已摆放 %d 号模型。",model)}
 case planeEditReset:
  delete(e.planeDrafts,key);return planeMsg("草稿已清空，请重新选择规格。",planeSizeActions(planeEditSize)...)
 case planeEditSubmit:
  if d.board.count==d.board.capacity(){
   id,err:=e.planeSubmit(robot,user,d.board);if err!=nil{return planeMsg("提交失败，草稿仍保留。",planeAct(planeEditSubmit))}
   delete(e.planeDrafts,key);return planeMsg(fmt.Sprintf("题目 #%d 已提交，审核命名通过后入库。",id),planeAct(planeEdit))
  };text="还未摆满，不能提交。"
 }
 m:=planeMsg(text+fmt.Sprintf("\n已摆 %d／%d 架。坐标 %s。",d.board.count,d.board.capacity(),d.board.spec.coordinates()),planeAct(planeModelText),planeInput("看指定机型",planeModelText),planeAct(planeEditReset))
 if d.board.count==d.board.capacity(){m.actions=append(m.actions,planeAct(planeEditSubmit))}else{m.actions=append(m.actions,planeInput("布阵",planeEditPlace))}
 m.board=&d.board;return m
}

func planeNumber(s string)(uint64,bool){n,err:=strconv.ParseUint(strings.TrimPrefix(s,"#"),10,64);return n,err==nil&&n>0}
func(e *gomokuEngine) planeAuditLocked(robot,verb,arg string)planeMenu{
 if verb==planeAudit||verb==planeLibrary{
  after,_:=planeNumber(arg);approved:=verb==planeLibrary
  list,more,err:=e.planeQuestionPage(robot,after,approved,0,0);if err!=nil{return planeMsg("题库不可读。")}
  title:="待审题";if approved{title="已入库题"};text:=title+"：";if len(list)==0{text+="暂无。"}
  var a []planeAction
  for _,x:=range list{text+="\n"+x.q.label(x.id);a=append(a,planeAction{fmt.Sprintf("预览 #%d",x.id),fmt.Sprintf("%s%d",planeAuditView,x.id),false})}
  if more{a=append(a,planeAction{"下一页",fmt.Sprintf("%s%d",verb,list[len(list)-1].id),false})}
  other:=planeLibrary;if approved{other=planeAudit};a=append(a,planeAct(other));return planeMsg(text,a...)
 }
 digits:=strings.TrimPrefix(arg,"#")
 split:=0;for split<len(digits)&&digits[split]>='0'&&digits[split]<='9'{split++}
 idText,name:=digits[:split],strings.TrimSpace(digits[split:])
 if verb!=planeApprove&&name!=""{return planeMsg("该指令只需要题号。",planeAct(planeAudit),planeAct(planeLibrary))}
 name=strings.TrimPrefix(name,"/")
 id,ok:=planeNumber(idText);if !ok{return planeMsg("请填写有效题号，例如「"+verb+"12」。",planeAct(planeAudit),planeAct(planeLibrary))}
 name=strings.TrimSpace(name)
 if verb==planeAuditView{
  q,err:=e.planeQuestion(robot,id);if err!=nil{return planeMsg("未找到该题。",planeAct(planeAudit),planeAct(planeLibrary))};b,ok:=q.board();if !ok{return planeMsg("该题棋盘数据无效。")}
  m:=planeMsg(q.label(id),planeAct(planeAudit),planeAct(planeLibrary));m.board=&b
  if q.Name==""{m.actions=append(m.actions,planeInput("填写题名后通过",fmt.Sprintf("%s%d",planeApprove,id)),planeAct(fmt.Sprintf("%s%d",planeReject,id)))}else{m.actions=append(m.actions,planeAct(fmt.Sprintf("%s%d",planeDelete,id)))};return m
 }
 if verb==planeApprove&&(name==""||!gomokuValidTitle(name)){return planeMsg("通过时请为题目命名（最多 24 字，保留内部空格），例如「通过飞机头题12 云海 双翼」。",planeInput("填写题名",fmt.Sprintf("%s%d",planeApprove,id)))}
 if err:=e.planeReview(robot,id,verb,name);err!=nil{return planeMsg("操作未完成："+err.Error(),planeAct(planeAudit),planeAct(planeLibrary))}
 return planeMsg(fmt.Sprintf("题目 #%d 操作完成。",id),planeAct(planeAudit),planeAct(planeLibrary))
}

// Optional explicit group scope: <group>|<parameters>. A scope never grants access.
func(e *gomokuEngine) planeMatchPrivateLocked(robot,user,verb,arg string,now time.Time,host bool)planeMenu{
 group,params,explicit:=strings.Cut(arg,"|");if !explicit{group,params="",arg}
 group=strings.TrimSpace(group);params=strings.TrimSpace(params)
 var r *gomokuRoom;var key gomokuKey;var side gomokuStone;var choices []planeAction
 for k,room:=range e.rooms{
  if k.robot!=robot||k.game!=planeMatchChess||room.table==nil||explicit&&k.group!=group||e.groupPushContext(k)==nil{continue}
  t:=room.table;if t.match.phase!=matchPrepare{continue}
  var s gomokuStone
  if host{if t.match.mode!="主持"||t.match.host!=user{continue}}else{
   if t.match.mode!="对战"{continue};if t.players[1]==user{s=1}else if t.players[2]==user{s=2}else{continue}
  }
  if !e.advance(k,room,now){return planeMsg(gomokuSaveErrorText)};if room.table==nil{continue}
  label:=matchDeploy;if host{label=matchAssign}
  if len(choices)<8{choices=append(choices,planeAction{label+" "+k.group,label+k.group+"|",false})}
  r,key,side=room,k,s
 }
 if len(choices)>1{return planeMsg("你有多场比赛，请点击对应群，或用「指令 群ID|参数」明确指定。",choices...)}
 if r==nil{return planeMsg("没有与你的身份匹配且正在准备的比赛。请确认是同一个机器人、未超时。")}
 var result planeMenu
 if !e.changeTables(key,func(){result=e.applyMatchPrivate(key,r.table,side,robot,verb,params,host,now)}){return planeMsg(gomokuSaveErrorText)}
 return result
}

func(e *gomokuEngine) applyMatchPrivate(key gomokuKey,t *gomokuTable,side gomokuStone,robot,verb,params string,host bool,now time.Time)planeMenu{
 b:=&t.plane
 sc:=func(v string)string{return v+key.group+"|"}
 left:=int((t.deadline.Sub(now)+time.Second-1)/time.Second)
 if host {
  next:=gomokuBlack;if b.fleet[gomokuWhite].count==0{next=gomokuWhite}
  who:="赤方";if next==gomokuWhite{who="青方"}
  if verb==matchPick||verb==matchRandom{
   var picked planePlacement
   if verb==matchPick{
    id,ok:=planeNumber(params);if !ok{return planeMsg("请填写已入库的题号。",planeAct(sc(matchAssign)))}
    q,err:=e.planeQuestion(robot,id);if err!=nil||q.Name==""||q.Size!=b.public.spec||q.Count!=b.public.limit{return planeMsg("该题未入库或规格不匹配。",planeAct(sc(matchAssign)))}
    picked,ok=q.board();if !ok{return planeMsg("该题数据无效。",planeAct(sc(matchAssign)))}
   }else{picked=planeGenerate(b.public.spec,b.public.limit,b.fleet[next.other()].cells)}
   if picked.count!=b.public.limit||picked.cells==b.fleet[next.other()].cells{return planeMsg("须分配两张不同的合法棋盘，请换一道题。",planeAct(sc(matchAssign)),planeAct(sc(matchRandom)))}
   b.fleet[next]=picked;b.public.count[next]=picked.count
   if planeMatchReady(t){e.planeNotifyStart(key,t,now);return planeMsg("两位玩家均已配题，请回原群对战。若未收到推送，群内发「查看飞机头比赛」。")}
   who="青方";if next==gomokuWhite{who="赤方"};params=""
  }
  after,_:=planeNumber(params);list,more,err:=e.planeQuestionPage(robot,after,true,b.public.spec,b.public.limit)
  text:=fmt.Sprintf("正在为%s配目标盘（还剩 %d 秒）。两位玩家必须用不同的题。",who,left)
  a:=[]planeAction{{"随机生成",sc(matchRandom),false}}
  if err!=nil{text+="\n题库暂不可读。"}else if len(list)==0{text+="\n此页没有符合规格的已审核题，可用系统随机生成。"}
  if len(list)>0{a=append(a,planeInput("输入题号",sc(matchPick)))}
  for _,x:=range list{text+="\n"+x.q.label(x.id);a=append(a,planeAction{fmt.Sprintf("选 #%d",x.id),sc(matchPick)+fmt.Sprint(x.id),false})}
  if more{a=append(a,planeAction{"下一页",sc(matchAssign)+fmt.Sprint(list[len(list)-1].id),false})}
  return planeMsg(text,a...)
 }
 own:=&b.fleet[side]
 text:=fmt.Sprintf("给对方出题，还剩 %d 秒。示例「比赛布阵2/E3上」；不写型号默认 1 号。",left)
 if verb==matchReset{*own=planePlacement{spec:b.public.spec,limit:b.public.limit};text="已清空你的布阵。"}else if params!=""{
  p,d,model,ok:=planePlaceArgs(params)
  if !ok{text="请填写型号、机头和朝向，例如 2/E3上。"}else if msg:=own.addModel(p,d,model);msg!=""{text=msg}else{text=fmt.Sprintf("已摆好 %d 号飞机。",model)}
 }
 b.public.count[side]=own.count
 if planeMatchReady(t){e.planeNotifyStart(key,t,now);return planeMsg("双方就绪，请回原群翻格。若未收到推送，群内发「查看飞机头比赛」。")}
 m:=planeMsg(text+fmt.Sprintf("\n已摆 %d／%d 架。",own.count,own.capacity()),planeInput("布阵",sc(matchDeploy)),planeAction{"清空布阵",sc(matchReset),false},planeAct(planeModelText),planeInput("看指定机型",planeModelText));copy:=*own;m.board=&copy;return m
}
func(e *gomokuEngine) planeNotifyStart(key gomokuKey,t *gomokuTable,now time.Time){
 n:=planeStartMatch(t,now);n.showBoard=false
 e.enqueueTimer(gomokuPushJob{kind:gomokuPushUpdate,key:key,auth:t.pushAuth,notice:n,expires:now.Add(15*time.Second)})
}
