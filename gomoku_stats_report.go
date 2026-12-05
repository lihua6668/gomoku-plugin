package main

import (
	"fmt"
	"sort"
	"strings"
)

func gomokuSignedZXB(n int64) string {
	if n < 0 { return "−" + strings.TrimPrefix(fmt.Sprint(n), "-") }
	if n > 0 { return fmt.Sprintf("+%d", n) }
	return "0"
}

func gomokuStatsKeyboard() string {
	rows := [][]Button{{
		{Label: gomokuTodayText, Data: gomokuTodayText, Style: 1, Type: 2, Permission: 2, Enter: true},
		{Label: gomokuYesterdayText, Data: gomokuYesterdayText, Style: 1, Type: 2, Permission: 2, Enter: true},
	}}
	keyboard, err := BuildKeyboard("", rows)
	if err != nil {
		gomoku.log("stats_keyboard_build_failed")
		return ""
	}
	return keyboard
}

func gomokuSendDailyStats(bee *BeeAPI, key gomokuKey, yesterday bool) {
	date, report, err := gomoku.dailyStats(key, yesterday)
	rows := report.rows
	label, day := "今日", "今天"
	if yesterday { label, day = "昨日", "昨天" }
	brand := gomokuTitle()
	heading := "棋类" + label + "统计\n"
	suffix := " · " + label + "统计\n" + date + "（北京时间）· 本群棋局玩法合计"
	header := heading + brand + suffix
	mdHeader := "## " + strings.ReplaceAll(heading+gomokuTitleEscape.Replace(brand)+suffix, "\n", "\n\n")
	keyboard := gomokuStatsKeyboard()
	send := func(markdown, noAvatars, plain string) {
		result, sendErr := bee.SendGroupMarkdownEx(key.group, markdown, keyboard, false)
		status := gomokuInterpretReceipt(result, sendErr)
		if markdown != noAvatars && (gomokuDetailTooLong(result, sendErr) || (status == gomokuRejectedFormat && !gomokuMarkdownUnavailable(result))) {
			// Keep the full leaderboard and buttons if the images cannot be sent.
			markdown = noAvatars
			result, sendErr = bee.SendGroupMarkdownEx(key.group, markdown, keyboard, false)
			status = gomokuInterpretReceipt(result, sendErr)
		}
		if (keyboard != "" || markdown != noAvatars) && status == gomokuRejectedFormat && !gomokuMarkdownUnavailable(result) {
			result, sendErr = bee.SendGroupMarkdownEx(key.group, noAvatars, "", false)
			status = gomokuInterpretReceipt(result, sendErr)
		}
		if status == gomokuRejectedFormat || gomokuDetailTooLong(result, sendErr) {
			gomokuSendPlain(bee, key.group, plain, "", freeGomoku)
			return
		}
		if status != gomokuDelivered { gomoku.log("stats_markdown_delivery_unconfirmed_no_retry") }
	}
	if err != nil {
		line := "统计暂不可用，请稍后再试。"
		md := mdHeader+"\n\n"+line
		send(md, md, header+"\n"+line)
		return
	}
	var count string
	if report.legacy {
		if report.games == 0 {
			count += "\n总局数：旧版未记录"
		} else {
			count += fmt.Sprintf("\n共记录 %d 局（仅含更新后结算，旧版局数未记录）", report.games)
		}
	} else {
		count += fmt.Sprintf("\n共 %d 局", report.games)
	}
	header += count
	mdHeader += strings.ReplaceAll(count, "\n", "\n\n")
	if len(rows) == 0 {
		line := day + "本群没有已结算的对局记录。"
		md := mdHeader+"\n\n"+line
		send(md, md, header+"\n"+line)
		return
	}
	sort.Slice(rows, func(i, j int) bool {
		if a, b := rows[i].net(), rows[j].net(); a != b { return a > b }
		return rows[i].id < rows[j].id
	})
	var page, noAvatars, plain strings.Builder
	boardHeader := mdHeader + "\n\n**净得失（zxb）**"
	page.WriteString(boardHeader)
	noAvatars.WriteString(boardHeader)
	plain.WriteString(header + "\n净得失（zxb）")
	for i, row := range rows {
		at := gomokuQQMarkdownAt(row.id)
		fallback := fmt.Sprintf("玩家 %d", i+1)
		avatar := ""
		if row.Departed {
			name := gomokuCleanNickname(row.Nickname)
			if name == "" { name = gomokuLookupNickname(bee, row.id) }
			if name != "" { fallback = name }
			at = gomokuTitleEscape.Replace(fallback)
		} else if at == "" {
			at = fallback
		} else if url := gomokuCachedAvatar(bee, key.robot, row.id); url != "" {
			avatar = "![#24px #24px](" + url + ") "
		}
		net := gomokuSignedZXB(row.net())
		fmt.Fprintf(&page, "\n\n%d\\. %s%s：**%s**", i+1, avatar, at, net)
		fmt.Fprintf(&noAvatars, "\n\n%d\\. %s：**%s**", i+1, at, net)
		fmt.Fprintf(&plain, "\n%d. %s：%s", i+1, fallback, net)
	}
	send(page.String(), noAvatars.String(), plain.String())
}
