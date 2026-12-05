package main

import (
	"strings"
	"time"
)

const (
	PluginName        = "五子棋"
	PluginAuthor      = "pzzx2015"
	PluginVersion     = "1.0.0"
	PluginDescription = ""
)

func pluginMetadata() PluginInfo {
	return PluginInfo{Name: PluginName, Author: PluginAuthor, Version: PluginVersion, Description: PluginDescription}
}

func onInitialize(args [][]byte) {
	if len(args) == 0 { return }
	if bee, err := NewBeeAPI(string(args[0])); err == nil {
		gomokuInitSettings(bee)
		_ = bee.Log("五子棋初始化完成")
	}
}

func gomokuInitSettings(bee *BeeAPI) string {
	dir, err := bee.GetAppDataDir()
	if err != nil { return "" }
	if err := gomokuLoadOwner(dir); err != nil { _ = bee.Log("主人 ID 配置读取失败，强制结束指令未启用。") }
	if err := gomokuLoadTitle(dir); err != nil { _ = bee.Log("棋局标题配置读取失败，使用默认标题。") }
	planeLoadAdmin(dir)
	return dir
}

func onEnable(args [][]byte) {
	var dir string
	var bee *BeeAPI
	if len(args) > 0 {
		if api, err := NewBeeAPI(string(args[0])); err == nil { bee=api; dir=gomokuInitSettings(bee) }
	}
	gomokuCleanBoardCache(dir)
	gomoku.start(dir)
	if bee!=nil {gomoku.refreshSavedPush(bee,gomokuRobotID(bee))}
}

func onDisable(_ [][]byte) {
	gomoku.close()
	closeSettingsWindow()
}

func onUnload(args [][]byte) { onDisable(args) }

func onSettings(args [][]byte) {
	if len(args) > 0 {
		if bee, err := NewBeeAPI(string(args[0])); err == nil { gomokuInitSettings(bee) }
	}
	showSettingsWindow()
}

func onChannelPrivate(_, _, _, _, _, _ string) int { return MessageContinue }
func onChannelMessage(_, _, _, _, _, _ string) int { return MessageContinue }
func onChannelEvent(_, _, _, _, _, _, _ string) int { return MessageContinue }
func onCommonEvent(robotJSON, groupID, userID, _, eventType, _ string) int {
	kind := EventType(eventType)
	switch kind {
	case EventGroupAddRobot, EventGroupDelRobot, EventGroupMemberAdd, EventGroupMemberRemove:
	default:
		return MessageContinue
	}
	bee, err := NewBeeAPI(robotJSON)
	if err != nil || groupID == "" || !gomokuValidOwnerID(groupID) { return MessageContinue }
	robot := gomokuRobotID(bee)
	if robot == "" || !gomokuValidOwnerID(robot) { return MessageContinue }
	key := gomokuKey{robot:robot,group:groupID}
	if kind==EventGroupAddRobot || kind==EventGroupDelRobot {
		gomoku.groupMembershipChanged(key)
	} else if gomokuSafeFragment(userID) {
		gomoku.updateMember(key,userID,kind==EventGroupMemberRemove,"")
	}
	return MessageContinue
}

func onPrivateMessage(robotJSON, friendID, message, _ string) int {
	bee, err := NewBeeAPI(robotJSON)
	if err != nil || !gomokuSafeFragment(friendID) { return MessageContinue }
 if planeRouteModel(bee,friendID,strings.TrimSpace(message),true) {return MessageIntercept}
 if planeRoutePrivate(bee,friendID,strings.TrimSpace(message)){return MessageIntercept}
	if verb, args, ok := planePrivateCommand(message); ok {
		planeHandlePrivate(bee, friendID, verb, args)
		return MessageIntercept
	}
	cmd := gomokuReadCommand(bee, message)
	if cmd.kind != gomokuHelp { return MessageContinue }
	gomokuSendHelp(bee, friendID, cmd.game, true)
	return MessageIntercept
}

func onGroupMessage(robotJSON, groupID, userID, message, _ string) int {
	received := time.Now()
	bee, err := NewBeeAPI(robotJSON)
	if err != nil || !gomokuSafeFragment(groupID) || !gomokuSafeFragment(userID) { return MessageContinue }
	if len(message)>512 { return MessageContinue }
	// Administrative commands must match the whole message, not a mention or prefix.
	text := strings.TrimSpace(message)
	robotID := gomokuRobotID(bee)
	if robotID == "" || !gomokuValidOwnerID(robotID) || !gomokuValidOwnerID(groupID) { return MessageContinue }
	groupKey := gomokuKey{robot:robotID,group:groupID}
	if text==gomokuAccessOn || text==gomokuAccessOff {
		if result, ok := gomoku.setGroupAccess(groupKey,userID,text==gomokuAccessOn); ok {
			_,_ = bee.Group(groupID).SendText(result)
		}
		return MessageContinue
	}
	if !gomoku.groupOpen(bee,groupKey) { return MessageContinue }
	if planeRouteModel(bee,groupID,text,false){return MessageIntercept}
	if result,handled:=planeRouteGroup(bee,groupID,userID,text,received);handled{return result}
	forceEndGlobal := text == gomokuForceEndGlobalText
	forceEnd := forceEndGlobal || text == gomokuForceEndGroupText
	var cmd gomokuCommand
	if !forceEnd {
		cmd = gomokuReadCommand(bee, message)
		if cmd.kind == gomokuUnknown { return MessageContinue }
  if cmd.game==planeMatchChess && cmd.kind!=gomokuHelp {return MessageContinue} // Match mutations only use the authorized group route.
	}
	if cmd.kind == gomokuHelp {
		gomokuSendHelp(bee, groupID, cmd.game, false)
		return MessageIntercept
	}
	// The model is a public reference; never dispatch it to the room engine.
	if cmd.kind == planeModel {
		planeSendModel(bee, groupID,0,false)
		return MessageIntercept
	}
	if forceEnd {
		result := gomoku.forceEnd(robotID, groupID, userID, forceEndGlobal)
		gomokuSendPlain(bee, groupID, gomokuTitle()+"-"+text+"\n"+result, "", freeGomoku)
		return MessageContinue // Other plugins can handle the same command with their own authorization.
	}
	key := gomokuKey{robot:robotID, group:groupID, game:cmd.game}
	switch cmd.kind {
	case marketMenu:
		marketSendMenu(bee, groupID)
		return MessageIntercept
	case gomokuCheckPush:
		gomokuCheckGroupPush(bee, key)
		return MessageIntercept
	case gomokuToday, gomokuYesterday:
		gomokuSendDailyStats(bee, key, cmd.kind == gomokuYesterday)
		return MessageContinue // Let other plugins reply to the same statistics command.
	case gomokuTodayDetail, gomokuYesterdayDetail:
		gomokuSendDailyDetail(bee, key, cmd.kind == gomokuYesterdayDetail)
		return MessageContinue
	}
	gomoku.refreshSavedPush(bee,robotID)
	if cmd.kind == gomokuCreate || cmd.kind == gomokuJoin || cmd.kind == gomokuChooseSpec { cmd.nickname = gomokuLookupNickname(bee, userID) }
	n := gomoku.handle(key, userID, cmd)
	if n.text=="" { return MessageContinue }
	key.game = n.game // shared move/resign may have resolved to another chess kind
	waitingSignup := n.stage == gomokuWaiting && (cmd.kind == gomokuCreate || cmd.kind == gomokuChooseSpec || cmd.kind == gomokuJoin || cmd.kind == gomokuView)
	startingOrViewing := n.stage == gomokuPlaying && (cmd.kind == gomokuJoin || cmd.kind == flightStart || cmd.kind == marketStart || ((key.game == flightChess || key.game == drinkChallenge || key.game == marketChess || key.game == planeChess) && cmd.kind == gomokuView))
	startingOrViewing = startingOrViewing || n.stage == gomokuDeploy || (key.game == numberBomb && n.stage == gomokuPlaying)
	if (waitingSignup || startingOrViewing) && gomokuQQID(groupID) {
		gomoku.attachSnapshot(key, n, gomokuReadPushAuth(bee), "")
	}
	if n.planeInvite { planeSendInvites(bee, key, &n) }
	gomokuReplyGroup(bee,key,n,&gomokuReplyTiming{start:received})
	return MessageIntercept
}
