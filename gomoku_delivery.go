package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const gomokuBoardCache = "board_cache"

func gomokuSafeFragment(s string) bool {
	return strings.TrimSpace(s) != "" && !strings.Contains(s, BeeSeparator) && !strings.ContainsAny(s, "\r\n\x00")
}

func gomokuImageURL(s string) string {
	s = strings.TrimSpace(s)
	if !gomokuSafeFragment(s) || strings.ContainsAny(s, " \t()<>\\") { return "" }
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "https" && u.Scheme != "http") { return "" }
	return s
}

// Accept a bare URL, Bee image message code, or an already formatted Markdown image.
func gomokuUploadedImageURL(raw string) string {
	raw = strings.TrimSpace(raw)
	if addr := gomokuImageURL(raw); addr != "" {
		return addr
	}
	if addr := gomokuImageURL(ImageDownloadURL(raw)); addr != "" {
		return addr
	}
	if strings.HasPrefix(raw, "![") && strings.HasSuffix(raw, ")") {
		if _, addr, ok := strings.Cut(strings.TrimSuffix(raw, ")"), "]("); ok {
			return gomokuImageURL(addr)
		}
	}
	return ""
}

// Ordinary QQ group messages use a different mention syntax from Bee Markdown.
func gomokuQQPlainAt(id string) string {
	if !gomokuQQID(id) { return "" }
	return "<@" + id + ">"
}

func gomokuQQMarkdownAt(id string) string {
	if !gomokuQQID(id) { return "" }
	return `<qqbot-at-user id="` + id + `" />`
}

func gomokuMarkdownUnavailable(result string) bool {
	r := strings.ToLower(result)
	if !strings.Contains(r, "markdown") || strings.Contains(r, "keyboard") || strings.Contains(r, "按钮") || strings.Contains(r, "图片") || strings.Contains(r, "image") {
		return false
	}
	return strings.Contains(r, "权限") || strings.Contains(r, "不支持") ||
		strings.Contains(r, "not enabled") || strings.Contains(r, "not supported") || strings.Contains(r, "not allowed")
}

type gomokuReceipt uint8

const (
	gomokuUnconfirmed gomokuReceipt = iota
	gomokuDelivered
	gomokuRejectedFormat
)

// A transport error, empty result or unfamiliar receipt never causes a resend.
// Downgrade only on an explicit format/feature rejection, not on quota or group permissions.
func gomokuInterpretReceipt(result string, err error) gomokuReceipt {
	if err != nil { return gomokuUnconfirmed }
	r := strings.TrimSpace(result)
	if strings.HasPrefix(r, "ROBOT1.0_") && gomokuSafeFragment(r) && !strings.ContainsAny(r, " \t") {
		return gomokuDelivered
	}
	for _, line := range []string{
		"不支持markdown消息", "不支持 markdown 消息", "不支持原生markdown", "不支持原生 markdown",
		"未开通markdown权限", "未开通 markdown 权限", "没有发送markdown消息的权限", "没有发送 markdown 消息的权限",
		"无markdown权限", "无 markdown 权限", "无原生markdown权限", "无原生 markdown 权限",
		"按钮格式错误", "不支持按钮", "不支持自定义按钮", "keyboard is not supported", "markdown格式错误", "markdown 格式错误", "markdown not enabled", "markdown is not supported", "invalid markdown", "invalid keyboard",
		"图片格式错误", "图片上传失败", "富媒体资源拉取失败", "富媒体资源转换失败", "upload media info fail", "convert media info fail",
	} {
		if strings.EqualFold(strings.TrimRight(r, "。.!！"), line) { return gomokuRejectedFormat }
	}
	return gomokuUnconfirmed
}

// Look up avatars by the exact Bee user ID; never infer a QQ number from an OpenID.
func gomokuAvatarURL(bee *BeeAPI, id string) string {
	if !gomokuSafeFragment(id) { return "" }
	raw, err := bee.ctx.GetAvatar(id, 100)
	if err != nil { return "" }
	return gomokuImageURL(raw)
}

func gomokuFillAvatars(bee *BeeAPI, robot string, n *gomokuNotice) {
	for side := gomokuBlack; int(side) < len(n.players); side++ {
		if n.avatars[side] == "" { n.avatars[side] = gomokuCachedAvatar(bee, robot, n.players[side]) }
	}
}

func gomokuBoardUnavailable(game chessKind) string {
	name := "棋盘图片"
	if game == drinkChallenge { name = "酒席插画" }
	return "\n" + name + "暂不可用，可稍后发送「" + game.words().view + "」。"
}

func gomokuMarkdown(n gomokuNotice, at func(string) string, line, boardURL string) string {
	text := gomokuWithClock(gomokuFormatNotice(n, at, true), n)
	brand := n.brand
	if brand == "" { brand = gomokuTitle() }
	prefix := "## "
	if n.game == drinkChallenge && n.stage == gomokuWaiting { prefix = "" }
	md := prefix + n.titleWith(gomokuTitleEscape.Replace(brand)) + "\n\n" + strings.ReplaceAll(text, "\n", "\n\n")
	if line != "" { md += "\n\n" + line }
	if boardURL != "" {
		width, height := gomokuImageSize, gomokuImageSize
		if n.game == drinkChallenge { width, height = drinkArtWidth, drinkArtHeight }
		if n.game == marketChess { width, height = marketImageSize, marketImageSize }
		if n.game == flightChess { width, height = flightImageWidth, flightImageHeight }
		if n.game == numberBomb { width, height = bombImageSize, bombImageSize }
		if isPlaneGame(n.game) { width, height = planeBoardWidth, planePublicHeight }
		if n.game == mineChess && n.mine.mode == mineDual { height = mineDualImageHeight }
		md += fmt.Sprintf("\n\n![#%dpx #%dpx](%s)", width, height, boardURL)
	}
	return md
}

func gomokuButtonFirst(game chessKind) bool { return isPlaneGame(game) || game == numberBomb || game == mineChess }

func gomokuSendHelp(bee *BeeAPI, target string, game chessKind, private bool) {
	var intro string
	if private {
		intro = "只在群内开局，请到群聊中使用对局指令。\n"
	}
	intro += gomokuLobbyHelp + "\n"
	helpMarkdown := func(withKeyboard bool) string {
		w := game.words()
		n := gomokuNotice{game: game, text: intro + game.help(func(command string, input bool) string {
			if withKeyboard && gomokuButtonFirst(game) && (command == w.create || command == w.view || command == w.help) {
				return "「" + command + "」"
			}
			return gomokuInline(bee, command, command, input || private)
		})}
		return gomokuMarkdown(n, func(string) string { return "" }, "", "")
	}
	var result string
	var err error
	if private {
		result, err = bee.SendFriendMarkdownEx(target, helpMarkdown(false), "", false, false)
	} else {
		keyboard := gomokuKeyboard(gomokuNotice{game: game})
		result, err = bee.SendGroupMarkdownEx(target, helpMarkdown(keyboard != ""), keyboard, false)
		if keyboard != "" && gomokuInterpretReceipt(result, err) == gomokuRejectedFormat && !gomokuMarkdownUnavailable(result) {
			result, err = bee.SendGroupMarkdownEx(target, helpMarkdown(false), "", false)
		}
	}
	switch gomokuInterpretReceipt(result, err) {
	case gomokuRejectedFormat:
		text := game.title() + "\n" + intro + game.help(nil)
		if private {
			_, _ = bee.Friend(target).SendText(text)
		} else {
			gomokuSendPlain(bee, target, text, "", game)
		}
	case gomokuUnconfirmed:
		gomoku.log("help_markdown_delivery_unconfirmed_no_retry")
	}
}

// Other senders without a table key must not reuse group board URLs.
func gomokuSendGroup(bee *BeeAPI, group string, n gomokuNotice) string {
	return gomokuSendGroupTimed(bee, gomokuKey{group:group,game:n.game}, n, nil)
}

// Return any uploaded board URL for this snapshot, independently of the send result.
func gomokuSendGroupTimed(bee *BeeAPI, key gomokuKey, n gomokuNotice, timing *gomokuReplyTiming) string {
	group:=key.group
	if n.brand == "" { n.brand = gomokuTitle() }
	mentions := make(map[string]string, 2)
	at := func(id string) string {
		if value, ok := mentions[id]; ok { return value }
		if !gomokuSafeFragment(id) { return "" }
		if s, err := bee.At(id); err == nil && gomokuSafeFragment(s) { mentions[id] = s; return s }
		gomoku.log("mention_build_failed")
		mentions[id] = gomokuQQMarkdownAt(id)
		return mentions[id]
	}
	cacheKey, cacheable := gomokuBoardKey(key,n)
	var path, imageURL string
	var rendered bool
	buildPath := func() {
		if !n.showBoard || rendered { return }
		rendered = true
		phase := time.Now()
		if dir, err := bee.GetAppDataDir(); err == nil && dir != "" {
			path, err = gomokuWriteBoard(filepath.Join(dir, gomokuBoardCache), n)
			if err != nil { gomoku.log("board_render_failed") }
		} else { gomoku.log("board_directory_unavailable") }
		if timing != nil {
			if path != "" {
				if info, err := os.Stat(path); err == nil { timing.boardBytes = info.Size() }
			}
			timing.board += time.Since(phase)
		}
	}
	defer func(){if path!=""{_ = os.Remove(path)}}()
	upload := func() string {
		buildPath()
		if path=="" {return ""}
		phase:=time.Now()
		if timing!=nil{defer func(){timing.upload+=time.Since(phase)}()}
		if raw, err := bee.ctx.UploadImage(path); err == nil {
			if url:=gomokuUploadedImageURL(raw);url!=""{
				if cacheable{gomokuBoardURLs.put(cacheKey,url,gomokuBoardURLTTL,128)}
				return url
			}
		}
		if raw, err := bee.TextImage(path); err == nil {
			if url:=gomokuUploadedImageURL(raw);url!=""{
				if cacheable{gomokuBoardURLs.put(cacheKey,url,gomokuBoardURLTTL,128)}
				return url
			}
		}
		gomoku.log("board_markdown_upload_unavailable")
		return ""
	}
	if cacheable{imageURL,_=gomokuBoardURLs.get(cacheKey)}
	reused:=imageURL!=""
	if reused && timing!=nil{timing.boardReused=true}
	if !reused && n.showBoard{imageURL=upload()}
	if timing != nil {
		phase, boardBefore, uploadBefore := time.Now(), timing.board, timing.upload
		defer func() { timing.delivery = time.Since(phase)-(timing.board-boardBefore)-(timing.upload-uploadBefore) }()
	}
	sendMarkdown := func(msg gomokuNotice, line, board, keyboard string) (gomokuReceipt, string) {
		if msg.showBoard && board == "" {
			if path == "" {
				msg.text += gomokuBoardUnavailable(msg.game)
			} else {
				if msg.game == drinkChallenge { msg.text += "\n酒席插画将单独发送。" } else { msg.text += "\n棋盘图片将单独发送。" }
			}
		}
		result, err := bee.SendGroupMarkdownEx(group, gomokuMarkdown(msg, at, line, board), keyboard, false)
		return gomokuInterpretReceipt(result, err), result
	}
	keyboard := gomokuKeyboard(n)
	buttonFirst := gomokuButtonFirst(n.game) || n.game==marketChess && n.market.housesEnabled
	var line string
	if !buttonFirst || keyboard == "" { line = gomokuCmdLine(bee, n) }
	board := imageURL
	status, result := sendMarkdown(n, line, board, keyboard)
	if status == gomokuRejectedFormat && !gomokuMarkdownUnavailable(result) {
		// Keep the board and mentions while removing optional decorations first.
		simple := n
		clear(simple.avatars[:])
		simple.marketBadges = [5]marketBadge{}
		simple.sideBadges = [3]marketBadge{}
		fallbackLine := ""
		if buttonFirst {
			fallbackLine = line
			if keyboard != "" { fallbackLine = gomokuCmdLine(bee, n) }
		}
		if line != "" || keyboard != "" || n.avatars != simple.avatars || n.marketBadges != simple.marketBadges || n.sideBadges != simple.sideBadges {
			gomoku.log("board_notice_markdown_simplified")
			status, result = sendMarkdown(simple, fallbackLine, board, "")
		}
		if status == gomokuRejectedFormat && board != "" && !gomokuMarkdownUnavailable(result) {
			gomoku.log("board_notice_markdown_without_image")
			if reused {gomokuBoardURLs.forget(cacheKey,imageURL)}
			imageURL,board="",""
			buildPath()
			status, _ = sendMarkdown(simple, fallbackLine, board, "")
		}
	}
	switch status {
	case gomokuDelivered:
		if n.showBoard && board == "" && path != "" {
			// This is only the missing image, never a second copy of the text or mentions.
			result, err := bee.Group(group).SendImage("", path)
			if gomokuInterpretReceipt(result, err) == gomokuDelivered {
				gomoku.log("board_image_sent_separately")
			} else {
				gomoku.log("board_image_separate_send_not_confirmed")
			}
		}
	case gomokuRejectedFormat:
		gomoku.log("markdown_format_rejected_downgrade")
		p := n
		if p.showBoard && path == "" { p.text += gomokuBoardUnavailable(p.game) }
		// Bee's ordinary reply can expose mention markup as text. Keep the side names
		// but leave the mention out when Markdown is explicitly rejected.
		text := p.titleWith(p.brand) + "\n" + gomokuWithClock(gomokuFormatNotice(p, func(string) string { return "" }, false), p)
		gomokuSendPlain(bee, group, text, path, p.game)
	default:
		gomoku.log("markdown_delivery_unconfirmed_no_retry")
	}
	return imageURL
}

func gomokuSendPlain(bee *BeeAPI, group, text, path string, game chessKind) {
	target := bee.Group(group)
	if path != "" {
		res, err := target.SendImage(text, path)
		switch gomokuInterpretReceipt(res, err) {
		case gomokuDelivered: return
		case gomokuRejectedFormat:
			gomoku.log("image_format_rejected_downgrade")
			text += gomokuBoardUnavailable(game)
		default:
			gomoku.log("image_delivery_unconfirmed_no_retry")
			return
		}
	}
	res, err := target.SendText(text)
	if gomokuInterpretReceipt(res, err) != gomokuDelivered { gomoku.log("text_delivery_unconfirmed_no_retry") }
}

func gomokuCleanBoardCache(dir string) {
	if dir == "" { return }
	cache := filepath.Join(dir, gomokuBoardCache)
	entries, err := os.ReadDir(cache)
	if err != nil { return }
	for _, entry := range entries {
		name := entry.Name()
		if entry.Type().IsRegular() && strings.HasPrefix(name, "gomoku-board-") && (strings.HasSuffix(name, ".png") || strings.HasSuffix(name, ".jpg")) {
			_ = os.Remove(filepath.Join(cache, name))
		}
	}
}
