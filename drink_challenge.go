package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"time"
)

const (
	drinkCupCount = 10
	drinkWinZXB = 4500
	drinkLossZXB = 5000
)

var drinkWords = chessWords{
	create: "饮酒", join: "加入饮酒", play: "饮酒", view: "查看饮酒",
	cancel: "取消饮酒", help: "饮酒帮助", moveName: "饮酒",
}

var drinkPayout = fmt.Sprintf("胜方 +%d zxb，败方 −%d zxb", drinkWinZXB, drinkLossZXB)

// Only the live table holds the hidden position. Snapshots expose the cups
// already drunk and whether the last one triggered the fictional outcome.
type drinkTable struct {
	cups, poisonCup int
	banquetURL string
}

type drinkPublic struct {
	cups int
	poisoned bool
}

func (d drinkTable) public() drinkPublic {
	return drinkPublic{cups: d.cups, poisoned: d.cups > 0 && d.cups == d.poisonCup}
}

func drinkHelp(f func(string, bool) string) string {
	w := drinkWords
	return "群内发送 " + f(w.create, false) + " 开席。席上十盏，其中一盏随机藏毒；另一位群友点击「挑战」或发送 " + f(w.join, false) + " 即开局。\n" +
		"发起人先饮，双方轮流发送 " + f(w.play, false) + "，每次依序饮一盏。在故事中饮到毒酒的一方落败。\n" +
		"报名限 3 分钟，开局前仅发起人可用 " + f(w.cancel, false) + " 撤席。用 " + f(w.view, false) + " 查看进度或最近结果。\n" +
		"每回合 100 秒，剩 60、40、20 秒各尝试提醒一次；超时判负，不算饮到毒酒。\n" + drinkPayout + "\n" + gomokuStatsHelp(f)
}

// Called with the engine lock held, after checking the current deadline.
func (e *gomokuEngine) handleDrink(key gomokuKey, r *gomokuRoom, now time.Time, user string, cmd gomokuCommand) gomokuNotice {
	t := r.table
	info := func(text string) gomokuNotice { return gomokuNotice{game: drinkChallenge, text: text} }
	w := drinkWords
	switch cmd.kind {
	case gomokuJoin:
		if user == t.players[gomokuBlack] { return info("发起人不能应自己的酒约。") }
		if t.running() { return info("酒局已开席，发送「查看饮酒」可旁观。") }
		cup, err := rand.Int(rand.Reader, big.NewInt(drinkCupCount))
		if err != nil { return t.notice("这回未能布好酒盏，请稍后再试「加入饮酒」。") }
		t.drink.poisonCup = int(cup.Int64()) + 1
		t.players[gomokuWhite], t.turn = user, gomokuBlack
		t.resetTurnClock(now)
		return t.notice("酒约已成，十盏齐备，一盏藏毒。依序举盏，由发起人先饮。")
	case gomokuCreate:
		if !t.running() { return t.notice("席已摆好，静候另一位赴约。") }
		if user != t.players[gomokuBlack] && user != t.players[gomokuWhite] {
			return info("只有席上两位可以饮酒。发送「" + w.view + "」可旁观。")
		}
		if user != t.players[t.turn] { return info("且待对座饮罢，尚未轮到你。发送「" + w.view + "」可查看当值。") }
		t.drink.cups++
		if t.drink.cups == t.drink.poisonCup {
			return e.settle(key, r, now, "一盏入喉，酒席骤寂。", t.turn.other())
		}
		t.turn = t.turn.other()
		t.stopPendingPush()
		t.resetTurnClock(now)
		return t.notice("杯落案上，灯火仍温。")
	case gomokuView:
		if !t.running() { return t.notice("席已摆好，静候一位赴约。") }
		return t.notice("酒席未散，且看席间情形。")
	case gomokuCancel:
		if t.running() { return info("酒局已开席，不能撤席。") }
		if user != t.players[gomokuBlack] { return info("仅发起人可在开局前撤席。") }
		return r.finish(now, "发起人已撤席，酒约作罢，不结算。", gomokuEmpty)
	default:
		return info("发送「饮酒帮助」查看酒局指令。")
	}
}

func drinkFormat(n gomokuNotice, text string, mention func(gomokuStone) string, markdown bool) string {
	who := func(side gomokuStone) string {
		if m := mention(side); m != "" { return m }
		if side == gomokuBlack { return "发起人" }
		return "应战者"
	}
	left := drinkCupCount - n.drink.cups
	switch n.stage {
	case gomokuWaiting:
		text = who(gomokuBlack) + " 发起饮酒挑战。\n" + text + "\n席上共十盏，其中一盏藏毒。群友可点击「挑战」或发送「加入饮酒」赴约。\n"
		if markdown { text += "> " }
		return text + drinkPayout
	case gomokuPlaying:
		if n.drink.cups == 0 {
			text += "\n赴约：" + who(gomokuWhite) + fmt.Sprintf("。席上尚余 %d 盏。", left)
		} else if n.text == "计时提醒。" {
			text += fmt.Sprintf("\n席上尚余 %d 盏。", left)
		} else {
			text += fmt.Sprintf("\n%s 饮下第 %d 盏，未中毒，安然无恙。席上尚余 %d 盏。", who(n.next.other()), n.drink.cups, left)
		}
		return text + "\n请 " + who(n.next) + " 发送「饮酒」接盏。"
	case gomokuFinished:
		if n.winner != gomokuEmpty {
			loser := n.winner.other()
			if n.drink.poisoned {
				text += fmt.Sprintf("\n%s 饮下第 %d 盏，毒发身亡。席上尚余 %d 盏。", who(loser), n.drink.cups, left)
			} else {
				text += fmt.Sprintf("\n%s 未在限时内举盏，判负；本回未饮。席上尚余 %d 盏。", who(loser), left)
			}
			text += fmt.Sprintf("\n胜方 %s：+%d zxb\n败方 %s：−%d zxb", who(n.winner), drinkWinZXB, who(loser), drinkLossZXB)
		}
	}
	return text
}
