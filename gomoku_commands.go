package main

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

const (
	gomokuYesterdayText = "昨日统计"
	gomokuTodayText = "崇仁坊统计"
	gomokuTodayDetailText = "崇仁坊明细"
	gomokuYesterdayDetailText = "昨日明细"
	chessClockHelp = "报名限时 3 分钟；每手 100 秒，剩 60、40、20 秒各尝试主动提醒一次，提醒下方有输入坐标、查看、认输三个按钮（取决于 QQ 支持）。超时判负并尝试播报。连续 10 分钟无有效走棋仅作兜底弃局。"
	gomokuCheckPushText = "推送自检"
)

var chessPayout = fmt.Sprintf("胜方 +%d zxb，负方 −%d zxb", chessWinZXB, chessLossZXB)

type chessWords struct {
	create, join, play, view, cancel, resign, help string
	example, alternateExample, moveName, coordHelp string
}

func (g chessKind) words() chessWords {
 if g == numberBomb { return bombWords }
	if g == drinkChallenge { return drinkWords }
	if g == marketChess { return marketWords }
	if g == planeChess { return planeWords }
 if g==planeMatchChess{return planeMatchWords}
	if g == mineChess { return mineWords }
	if g == weiqiChess { return weiqiWords }
	if g >= ticChess { return extraWords(g) }
	if g == jungleChess {
		return chessWords{"走兽棋", "加入走兽棋", "走", "查看走兽棋", "取消走兽棋", "走兽棋认输", "走兽棋帮助", "走 A1 A2", "走1aA2", "走棋", "（列 A–G、行 1–9，从红方一侧看）。先写起点再写终点，指令后和两坐标之间的空格都可省略。每个坐标字母或数字都可写在前，字母不分大小写。"}
	}
	if g == chineseChess {
		return chessWords{"象棋", "加入象棋", "走", "查看象棋", "取消象棋", "象棋认输", "象棋帮助", "走 B3 E3", "走3bE3", "走棋", "（列 A–I、行 1–10，从红方一侧看）。先写起点再写终点，指令后和两坐标之间的空格都可省略。每个坐标字母或数字都可写在前，字母不分大小写。"}
	}
	return chessWords{"五子棋", "加入五子棋", "下", "查看棋盘", "取消五子棋", "认输", "五子棋帮助", "下 H8", "下8h", "落子", "（列 A–O、行 1–15）。指令后的空格可省略，坐标可字母在前或数字在前，字母不分大小写。"}
}

func (g chessKind) sideName(side gomokuStone) string {
	switch g {
	case ticChess: if side == gomokuBlack { return "X" }; return "O"
	case westernChess: if side == gomokuBlack { return "白" }; return "黑"
	case militaryChess: if side == gomokuBlack { return "先手" }; return "后手"
	case flightChess: return flightColors[side]
	case planeChess,planeMatchChess: if side == gomokuBlack { return "青" }; return "赤"
	}
	if g == jungleChess {
		if side == gomokuBlack { return "红" }
		return "蓝"
	}
	if g == chineseChess {
		if side == xiangqiRed { return "红" }
		return "黑"
	}
	if side == gomokuBlack { return "黑" }
	return "白"
}

func (g chessKind) title() string { return g.titleWith(gomokuTitle()) }

func (n gomokuNotice) titleWith(brand string) string {
 if n.game == marketChess {
  return brand + "-" + marketModeName(n.market.housesEnabled)
 }
 return n.game.titleWith(brand)
}

func (g chessKind) titleWith(brand string) string {
	if g == drinkChallenge { return brand + "-饮酒挑战" }
	return brand + "-" + g.words().create
}

// Help pages mark command occurrences explicitly rather than replacing words in prose.
// The formatter's input flag is used by move examples so a tap only fills the chat box.
func (g chessKind) help(format func(command string, input bool) string) string {
	markdown := format != nil
	if format == nil {
		format = func(command string, _ bool) string { return "「" + command + "」" }
	}
	if g == numberBomb { return bombHelp(format) }
	if g == drinkChallenge { return drinkHelp(format) }
	if g == marketChess { return marketHelp(format) }
	if g == planeChess { return planeHelp(format, markdown) }
 if g==planeMatchChess{return planeMatchHelp(format)}
	if g == mineChess { return mineHelp(format, markdown) }
	if g == weiqiChess { return weiqiHelp(format) }
	if g >= ticChess { return extraHelp(g, format) }
	w := g.words()
	text := "群内发送 " + format(w.create, false) + " 开桌，另一位玩家发送 " + format(w.join, false) + "，房主执" + g.sideName(gomokuBlack) + "先行。\n"

	text += "坐标示例：" + format(w.example, true) + " 或 " + format(w.alternateExample, true) + " " + w.coordHelp + "\n"
	text += "用 " + format(w.view, false) + " 查看盘面、剩余时间或最近结果。\n"
	text += "开局前仅房主可发送 " + format(w.cancel, false) + "；开局后玩家可发送 " + format(w.resign, false) + "。\n"
	if g == chineseChess {
		text += "红方底线为第 1 行；将死或困毙判负，同一盘面且同一方走累计出现三次判和，不单独裁定长将、长捉。\n"
	} else if g == jungleChess {
		text += "红方底线为第 1 行。棋子大小：象、狮、虎、豹、狼、狗、猫、鼠；一般只走上下左右一格，鼠可吃象，象通常不能吃鼠。\n"
		text += "鼠可入河，水陆之间不能吃子；狮虎可直线跳河，水中有任何一方的鼠挡路就不能跳。棕色洞口是兽穴，不可进己方兽穴；橙色菱形是陷阱，敌棋在己方陷阱里可被任意己方棋子吃掉。\n"
		text += "进对方兽穴、吃光对方棋子，或对方无合法走法即获胜；同盘面且同一方走累计三次判和。也可用 " + format("认输", false) + "。\n"
		if !jungleLoadArt().ready { text += "棋子图片尚未齐全，暂不能开桌。\n" }
	} else {
		text += "无禁手，五子或长连获胜；满盘无胜者为和棋。\n"
	}
	text += gomokuStatsHelp(format) + "\n"
	return text + chessClockHelp + "\n" + chessPayout + "\n" + format(w.help, false)
}

func gomokuStatsHelp(format func(string, bool) string) string {
	return "群内用 " + format(gomokuTodayText, false) + " 查本群今天的 zxb 得失合计，用 " + format(gomokuYesterdayText, false) + " 查昨天。逐局得失用 " + format(gomokuTodayDetailText, false) + " 或 " + format(gomokuYesterdayDetailText, false) + " 查看（北京时间）。"
}

// A compact move must start with a coordinate-like suffix so ordinary chat
// such as 「下班」 or 「走路」 is not intercepted as a move command.
func gomokuMoveArgs(message, verb string) (string, bool) {
	args, ok := strings.CutPrefix(message, verb)
	if !ok { return "", false }
	trimmed := strings.TrimLeftFunc(args, unicode.IsSpace)
	if args == "" || len(trimmed) != len(args) { return trimmed, true }
	first := args[0]
	if first >= '0' && first <= '9' { return args, true }
	return args, len(args) >= 2 && (first >= 'A' && first <= 'Z' || first >= 'a' && first <= 'z') && args[1] >= '0' && args[1] <= '9'
}

func gomokuParseMove(game chessKind, args string) gomokuCommand {
	c := gomokuCommand{kind:gomokuPlay, game:game}
	fields := strings.Fields(args)
	if game == mineChess {
		c.pos, c.valid = gomokuParsePoint(strings.Join(fields, ""))
		return c
	}
	if game == weiqiChess {
		if len(fields)==1 { c.pos,c.valid=chessParsePoint(fields[0],weiqiMax) }
		return c
	}
	if game == freeGomoku || game == ticChess {
		if len(fields) == 1 { c.pos, c.valid = gomokuParsePoint(fields[0]) }
		if game == ticChess { c.valid = c.valid && extraBounds(c.pos,3,3) }
		return c
	}
	if game == westernChess && len(fields)>0 {
		i:=len(fields)-1; s:=strings.ToLower(fields[i]); last:=s[len(s)-1]
		if strings.ContainsRune("qrbn",rune(last)) {
			// A digit-first target can itself end in B; strip only a promotion suffix.
			joined:=strings.Join(fields, "")
			if len(joined)==5 || len(joined)==6 && joined[len(joined)-2]=='=' {
				c.promotion=last; fields[i]=strings.TrimSuffix(s[:len(s)-1],"="); if fields[i]=="" {fields=fields[:i]}
			}
		}
	}
	parsePair := func(a, b string) bool {
		from, okFrom := gomokuParsePoint(a)
		to, okTo := gomokuParsePoint(b)
		inBounds := xiangqiInBounds
		switch game {
		case jungleChess: inBounds = jungleInBounds
		case westernChess: inBounds = func(p gomokuPoint) bool { return extraBounds(p,8,8) }
		case militaryChess: inBounds = func(p gomokuPoint) bool { return extraBounds(p,5,12) }
		}
		if !okFrom || !okTo || !inBounds(from) || !inBounds(to) { return false }
		c.from, c.pos, c.valid = from, to, true
		return true
	}
	switch len(fields) {
	case 1:
		// Each coordinate is two or three ASCII characters. Check both
		// boundaries: a run of digits can straddle two coordinates (A110B).
		s := fields[0]
		if len(s) >= 4 && len(s) <= 6 {
			for split := 2; split <= 3 && split <= len(s)-2; split++ {
				if parsePair(s[:split], s[split:]) { break }
			}
		}
	case 2:
		parsePair(fields[0], fields[1])
	}
	return c
}

func gomokuParseCommand(message string) gomokuCommand {
	s := strings.TrimSpace(message)
	if s == "" { return gomokuCommand{} }
	if base, id := gomokuSplitLobbyCommand(s); id != "" {
		if _, nested := gomokuSplitLobbyCommand(base); nested != "" { return gomokuCommand{} }
		c := gomokuParseCommand(base)
		switch c.kind {
		case gomokuJoin, gomokuCancel, gomokuChooseSpec, gomokuChooseMode, flightStart, marketStart, bombStart:
			c.lobbyID = id
			return c
		}
		return gomokuCommand{}
	}
	switch s {
	case marketName:
		return gomokuCommand{kind: marketMenu, game: marketChess}
	case marketStandardCommand, marketAdvancedName:
		return gomokuCommand{kind: gomokuCreate, game: marketChess, marketAdvanced: s == marketAdvancedName}
	case gomokuCheckPushText: return gomokuCommand{kind:gomokuCheckPush}
	case gomokuYesterdayText: return gomokuCommand{kind:gomokuYesterday}
	case gomokuTodayText: return gomokuCommand{kind:gomokuToday}
	case gomokuTodayDetailText: return gomokuCommand{kind:gomokuTodayDetail}
	case gomokuYesterdayDetailText: return gomokuCommand{kind:gomokuYesterdayDetail}
	case planeModelText: return gomokuCommand{kind:planeModel, game:planeChess}
	case "认输": return gomokuCommand{kind:gomokuResign, game:freeGomoku, shared:true}
	}
	if cmd := parseBoardSpecCommand(s); cmd.kind != gomokuUnknown { return cmd }
	if cmd := bombParseAction(s); cmd.kind != gomokuUnknown { return cmd }
	if cmd := marketAction(s); cmd.kind != gomokuUnknown { return cmd }
	if cmd := marketFinanceAction(s); cmd.kind != gomokuUnknown { return cmd }
	if cmd := weiqiCommand(s); cmd.kind != gomokuUnknown { return cmd }
	if args, ok := gomokuMoveArgs(s, mineWords.play); ok { return gomokuParseMove(mineChess, args) }
	if cmd := extraCommand(s); cmd.kind != gomokuUnknown { return cmd }
	if args, ok := gomokuMoveArgs(s, chineseChess.words().play); ok {
		return gomokuCommand{kind:gomokuPlay, game:chineseChess, shared:true, args:args}
	}
	if args, ok := gomokuMoveArgs(s, freeGomoku.words().play); ok { return gomokuParseMove(freeGomoku, args) }
	if args, ok := gomokuMoveArgs(s, planeWords.play); ok {
		p, valid := gomokuParsePoint(strings.Join(strings.Fields(args),""))
		return gomokuCommand{kind:gomokuPlay,game:planeChess,pos:p,valid:valid}
	}
	for _, game := range chessKinds {
		w := game.words()
		c := gomokuCommand{game:game}
		switch s {
		case w.create: c.kind = gomokuCreate
		case w.join: c.kind = gomokuJoin
		case w.view: c.kind = gomokuView
		case w.cancel: c.kind = gomokuCancel
		case w.resign: c.kind = gomokuResign
		case w.help: c.kind = gomokuHelp
		}
		if c.kind != gomokuUnknown { return c }
	}
	return gomokuCommand{}
}

func gomokuReadCommand(bee *BeeAPI, message string) gomokuCommand {
	if len(message) > 512 { return gomokuCommand{} }
	if cmd := gomokuParseCommand(message); cmd.kind != gomokuUnknown { return cmd }
	// Only consult the SDK when the message could end in a supported command.
	s := strings.TrimSpace(message)
	possible := strings.HasSuffix(s, planeModelText) || strings.HasSuffix(s, gomokuCheckPushText) || strings.HasSuffix(s, gomokuTodayText) || strings.HasSuffix(s, gomokuYesterdayText) || strings.HasSuffix(s, gomokuTodayDetailText) || strings.HasSuffix(s, gomokuYesterdayDetailText) || strings.Contains(s, westernDrawText) || strings.HasSuffix(s, flightRollText) || strings.HasSuffix(s, flightStartText) || strings.HasSuffix(s, flightResumeText)
	for _, op := range marketOps { if strings.HasSuffix(s, op.text) { possible = true; break } }
	if !possible && strings.Contains(s,"大富翁") {
		for _, op := range marketFinanceOps { if i:=strings.LastIndex(s,op.text); i>=0 && marketFinanceAction(s[i:]).kind!=gomokuUnknown { possible=true;break } }
	}
	for _, game := range [...]chessKind{mineChess, planeChess, numberBomb} {
		if i := strings.LastIndex(s, game.words().create); i >= 0 && parseBoardSpecCommand(s[i:]).kind != gomokuUnknown { possible = true }
	}
	fields := strings.Fields(s)
	for _, field := range fields {
		if _, ok := gomokuMoveArgs(field,"翻"); ok { possible = true }
		if weiqiCommand(field).kind != gomokuUnknown { possible = true }
	}
	for _, game := range chessKinds {
		w := game.words()
		for _, word := range [...]string{w.create, w.join, w.view, w.cancel, w.resign, w.help, w.play} {
			if word != "" && strings.HasSuffix(s, word) { possible = true; break }
		}
		for _, field := range strings.Fields(s) {
			if _, ok := gomokuMoveArgs(field, w.play); ok { possible = true; break }
		}
	}
	if !possible {
		_, id := gomokuSplitLobbyCommand(s)
		possible = id != ""
	}
	if !possible { return gomokuCommand{} }
	mentioned, cleaned, err := bee.ParseMention(message)
	if err == nil && mentioned { return gomokuParseCommand(cleaned) }
	return gomokuCommand{}
}

func gomokuFormatNotice(n gomokuNotice, at func(string) string, markdown bool) string {
	text := n.text
	if n.signupReminder { return gomokuSignupText(n, at) }
	mention := func(side gomokuStone) string {
		m := at(n.players[side])
		if m != "" && markdown && n.avatars[side] != "" { return "![#24px #24px](" + n.avatars[side] + ")" + m }
		return m
	}
	if n.game == numberBomb { return bombFormat(n, mention, markdown) }
	if n.game == drinkChallenge { return drinkFormat(n, text, mention, markdown) }
	if n.game == flightChess { return flightFormat(n,text,mention) }
	if n.game == marketChess { return marketFormat(n,text,mention,markdown) }
	if n.game==planeMatchChess{return planeMatchFormat(n,at,markdown)}
 if n.game==planeChess {return planeFormat(n,at,markdown)}
	if n.game == mineChess { return mineFormat(n,at,markdown) }
	if n.game == weiqiChess && n.stage == gomokuWaiting { text += fmt.Sprintf("\n本局为 %d 路。",n.weiqi.size) }
	if n.game == weiqiChess && n.stage == gomokuPlaying && n.weiqi.scoring {
		status:=func(s gomokuStone) string { if n.weiqi.confirmed[s] {return "已确认"};return "待确认" }
		return text + "\n数子中，单手计时暂停。预估：" + n.weiqi.scoreText() + "\n黑方：" + status(gomokuBlack) + "；白方：" + status(gomokuWhite) + "。"
	}
	if n.game == militaryChess && n.military.firstColor != 0 && n.stage == gomokuPlaying { text += "\n房主执"+jungleChess.sideName(n.military.firstColor)+"方，另一位执"+jungleChess.sideName(n.military.firstColor.other())+"方。" }
	switch n.stage {
	case gomokuWaiting:
		text += "\n房主："
		if m := mention(gomokuBlack); m != "" { text += m } else { text += "执" + n.game.sideName(gomokuBlack) + "先行" }
	case gomokuPlaying:
		text += "\n轮到" + n.game.sideName(n.next) + "方" + n.game.words().moveName
		if m := mention(n.next); m != "" { text += "：" + m }
	case gomokuFinished:
		if n.winner != gomokuEmpty {
			loser := n.winner.other()
			text += fmt.Sprintf("\n胜方（%s方）%s：+%d zxb", n.game.sideName(n.winner), mention(n.winner), chessWinZXB)
			text += fmt.Sprintf("\n负方（%s方）%s：−%d zxb", n.game.sideName(loser), mention(loser), chessLossZXB)
		}
	}
	if n.signupRules {
		text += "\n"
		if markdown { text += "> " }
		text += chessPayout
	}
	return text
}

func gomokuWithClock(text string, n gomokuNotice) string {
	if n.deadline.IsZero() { return text }
	left := time.Until(n.deadline)
	if left <= 0 { return text + "\n该时限已到，发送「" + n.game.words().view + "」刷新。" }
	sec := (left + time.Second - 1) / time.Second
	if n.stage == gomokuChoosingSpec { return text + fmt.Sprintf("\n选局还剩 %d 秒。", sec) }
	if n.stage == gomokuWaiting { return text + fmt.Sprintf("\n报名还剩 %d 秒。", sec) }
	if n.stage == gomokuDeploy {
		if n.game == planeMatchChess && n.matchMode == "主持" { return text + fmt.Sprintf("\n配题还剩 %d 秒。", sec) }
		return text + fmt.Sprintf("\n布阵还剩 %d 秒。", sec)
	}
	if n.game == marketChess && n.stage == gomokuPlaying {
		switch n.market.phase {
		case marketAuction: return text + fmt.Sprintf("\n拍卖剩余 %d 秒。",sec)
		case marketRentRescue: return text + fmt.Sprintf("\n抵押救急剩余 %d 秒。",sec)
		}
		if n.market.player[n.next].auto { return text }
	}
	if n.game == drinkChallenge || n.game == marketChess || n.game == numberBomb { return text + fmt.Sprintf("\n本回合剩余 %d 秒。", sec) }
	return text + fmt.Sprintf("\n本手剩余 %d 秒。", sec)
}
