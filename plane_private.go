package main

import (
 "fmt"
 "os"
 "path/filepath"
 "time"
)

func planePrivateGuide(spec boardSpec) string {
 return fmt.Sprintf("本局为 %s（%s）。请在 3 分钟内私聊摆满 %d 架飞机，例如「布阵E3上」或「布阵3e上」。朝向为上、右、下、左。可用「布阵2/E3上」选择 2 号机型，不写型号默认 1 号；「飞机模型」看总览。发送「飞机头布阵」查看自己的棋盘；如需清空重摆，发送「重摆飞机头」。双方摆满后回原群攻击。不要在群里发布阵坐标。",spec.dimensions(),spec.coordinates(),spec.fleet())
}

func gomokuRobotID(bee *BeeAPI) string {
 id:=bee.ctx.RobotID
 if !gomokuSafeFragment(id) {id,_=bee.ctx.GetRobotID()}
 return id
}

func planeSendInvites(bee *BeeAPI,key gomokuKey,n *gomokuNotice) {
 missed:=false
 for s:=gomokuBlack;s<=gomokuWhite;s++ {
  if !gomoku.planeInviteCurrent(key,*n) {return}
  result,err:=bee.Friend(n.players[s]).SendActiveText(planeChess.title()+"\n"+planePrivateGuide(n.plane.spec))
  if gomokuInterpretReceipt(result,err)!=gomokuDelivered {missed=true}
 }
 if missed { n.text+="\n部分私聊未确认送达。没收到的玩家请先添加机器人为好友（如需），主动私聊发送「飞机头布阵」。不要在群里发机位。" } else { n.text+="\n已尝试私聊发布阵说明，请到与机器人的私聊操作。" }
}

func (e *gomokuEngine) planeInviteCurrent(key gomokuKey,n gomokuNotice)bool{
 e.mu.Lock()
 defer e.mu.Unlock()
 r:=e.rooms[key]
 return r!=nil && r.table!=nil && r.table.plane.deploying && (key.game!=planeMatchChess || r.table.match.host==n.matchHost) && r.table.players==n.players && r.table.lobbyID==n.lobbyID && r.table.deadline.Equal(n.deadline) && time.Now().Before(n.deadline)
}

// Resolve a private command by the exact event sender ID and robot ID. No
// nickname, user-supplied group/ID or guessed cross-scope identity is trusted.
func (e *gomokuEngine) handlePlanePrivate(robot,user,verb,args string)(text string,board planePlacement,show bool){
 e.mu.Lock()
 defer e.mu.Unlock()
 now:=time.Now()
 var room *gomokuRoom
 var key gomokuKey
 var side gomokuStone
 for k,r:=range e.rooms {
  if k.game!=planeChess || k.robot!=robot || r.table==nil || !r.table.running() || e.groupPushContext(k)==nil {continue}
  t:=r.table
  var s gomokuStone
  for p:=gomokuBlack;p<=gomokuWhite;p++ {if t.players[p]==user {s=p;break}}
  if s==0 {continue}
  if !e.advance(k,r,now){return gomokuSaveErrorText,board,false}
  if r.table==nil {continue}
  if room!=nil {return "你有不止一桌飞机头，无法确定要操作哪桌。请回群处理后再试。",board,false}
  room,key,side=r,k,s
 }
 if room==nil {return "未找到与你当前私聊身份匹配的飞机头对局。请确认是同一机器人、在群里已挑战成功且未超时。若服务器提供的群聊与私聊标识不一致，不能用该私聊布阵。",board,false}
 ok:=e.changeTables(key,func(){text,board,show=e.applyPlanePrivate(key,room.table,side,verb,args,now)})
 if !ok{return gomokuSaveErrorText,planePlacement{},false}
 return
}

func (e *gomokuEngine) applyPlanePrivate(key gomokuKey,t *gomokuTable,side gomokuStone,verb,args string,now time.Time)(text string,board planePlacement,show bool){
 b:=&t.plane
 own:=&b.fleet[side]
 notify:=func(text string){
  n:=t.notice(text)
  n.showBoard=false // Open the group view to render; the worker never uploads private images.
  e.enqueueTimer(gomokuPushJob{kind:gomokuPushUpdate,key:key,auth:t.pushAuth,notice:n,expires:now.Add(15*time.Second)})
 }
 switch verb {
 case planePrivateView,planeWords.view:
  text=planePrivateGuide(b.public.spec)
  if !b.deploying {text="双方已开始对战。这里只展示你的棋盘，请回群攻击或查看公开战况。"}
 case planePrivateReset,planePlaceVerb:
  if !b.deploying {return "对战已开始，不能改动布阵。",*own,true}
  if verb==planePrivateReset {
   *own=planePlacement{spec:b.public.spec}
   b.public.count[side]=0
   text="已清空你的布阵。"
  } else {
   head,dir,model,ok:=planePlaceArgs(args)
   if !ok || !own.spec.contains(head) {return "本局坐标为 "+own.spec.coordinates()+"。请写机头坐标和朝向，如「布阵E3上」或「布阵3e上」。",*own,true}
   if message:=own.addModel(head,dir,model);message!="" {return message,*own,true}
   b.public.count[side]=own.count
   text=fmt.Sprintf("已摆放第 %d 架。",own.count)
  }
  if b.public.count[gomokuBlack]==b.public.spec.fleet() && b.public.count[gomokuWhite]==b.public.spec.fleet() {
   b.deploying=false
   t.resetTurnClock(now)
   notify("双方已就位！房主先攻击，可发「攻击D5」。")
   return text+" 双方已就位，请回群对战，房主先行。若原群未收到开战推送，可发「查看飞机头」。",*own,true
  }
  if own.count==b.public.spec.fleet() {text+=" 你已就绪，等待对手。"}
 }
 text+=fmt.Sprintf("\n你的飞机：%d／%d 架。",own.count,b.public.spec.fleet())
 if b.deploying {text+=fmt.Sprintf("布阵还剩 %d 秒。",(t.deadline.Sub(now)+time.Second-1)/time.Second)}
 return text,*own,true
}

func planeHandlePrivate(bee *BeeAPI,friend,verb,args string){
 robot:=gomokuRobotID(bee)
 target:=bee.Friend(friend)
 if !gomokuSafeFragment(robot) {_,_=target.SendText("无法识别当前机器人，未执行布阵指令。");return}
 gomoku.refreshSavedPush(bee,robot)
 text,b,show:=gomoku.handlePlanePrivate(robot,friend,verb,args)
 text=planeChess.title()+"\n"+text
 if show {
  if dir,err:=bee.GetAppDataDir();err==nil && dir!="" {
   if path,err:=planeWritePrivate(filepath.Join(dir,gomokuBoardCache),b);err==nil {
    defer os.Remove(path)
    result,err:=target.SendImage(text,path)
    switch gomokuInterpretReceipt(result,err){
    case gomokuDelivered:return
    case gomokuUnconfirmed:gomoku.log("plane_private_image_delivery_unconfirmed_no_retry");return
    }
   }
  }
  text+="\n布阵图暂不可用，可私聊发送「飞机头布阵」刷新。"
 }
 _,_=target.SendText(text)
}
