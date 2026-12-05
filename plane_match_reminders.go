package main

import "strings"

const planeMatchPendingHost uint8 = 1

func planeMatchPending(n gomokuNotice) uint8 {
	if n.stage != gomokuDeploy || n.matchPhase != matchPrepare { return 0 }
	if n.matchMode == "主持" && n.matchHost != "" &&
		(n.plane.count[gomokuBlack] < n.plane.capacity() || n.plane.count[gomokuWhite] < n.plane.capacity()) {
		return planeMatchPendingHost
	}
	var pending uint8
	if n.matchMode == "对战" {
		for s := gomokuBlack; s <= gomokuWhite; s++ {
			if n.players[s] != "" && n.plane.count[s] < n.plane.capacity() { pending |= 1 << s }
		}
	}
	return pending
}

func planeMatchPrepareText(n gomokuNotice, at func(string) string, markdown bool) string {
	pending := planeMatchPending(n)
	if pending == planeMatchPendingHost {
		target := at(n.matchHost)
		if target == "" { target = "主持人" }
		return "配题提醒：请 " + target + " 私聊机器人发送「" + matchAssign + "」，完成两位玩家的配题。"
	}
	var targets []string
	for s := gomokuBlack; s <= gomokuWhite; s++ {
		if pending & (1 << s) == 0 { continue }
		label := gomokuSideLabel(n, s, markdown)
		if mention := at(n.players[s]); mention != "" { label += " " + mention }
		targets = append(targets, label)
	}
	return "布阵提醒：请 " + strings.Join(targets, "、") + " 私聊机器人发送「" + matchDeploy + "」，完成布阵。不要在群里发送机位。"
}

// Refresh the recipients after the push worker has obtained a token: a player
// may have finished while the job was queued, leaving only the other to ping.
func (e *gomokuEngine) planeMatchReminderNotice(p *gomokuPushWorker, job gomokuPushJob) (gomokuNotice, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	r := e.rooms[job.key]
	if e.push != p || r == nil || r.table == nil || r.table.lobbyID != job.notice.lobbyID || !r.table.deadline.Equal(job.notice.deadline) { return gomokuNotice{}, false }
	n := r.table.notice("")
	n.matchPrepareReminder = true
	return n, planeMatchPending(n) != 0
}
