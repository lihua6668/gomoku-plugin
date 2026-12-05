package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	gomokuTokenURL = "https://bots.qq.com/app/getAppAccessToken"
	gomokuGroupURL = "https://api.sgroup.qq.com/v2/groups/"
)

type gomokuPushAuth struct { appID, secret string }

func (a gomokuPushAuth) valid() bool { return gomokuQQID(a.appID) && a.secret != "" }

func gomokuQQID(id string) bool {
	if len(id) == 0 || len(id) > 128 { return false }
	for _, c := range id {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || c == '-') { return false }
	}
	return true
}

type gomokuQQToken struct {
	value string
	until time.Time
}

type gomokuQQReply struct {
	ID string `json:"id"`
	FileInfo string `json:"file_info"`
	Token string `json:"access_token"`
	Expires json.RawMessage `json:"expires_in"`
	Code int `json:"code"`
	Message string `json:"message"`
}

type gomokuQQMessage struct {
	Content string `json:"content"`
	Type int `json:"msg_type"`
	Markdown map[string]string `json:"markdown,omitempty"`
	Keyboard json.RawMessage `json:"keyboard,omitempty"`
	Media map[string]string `json:"media,omitempty"`
	// No msg_id or event_id: these are proactive notices, never delayed replies.
}

func gomokuQQPost(ctx context.Context, client *http.Client, endpoint, token string, data any) (int, gomokuQQReply) {
	var reply gomokuQQReply
	body, err := json.Marshal(data)
	if err != nil { return 0, reply }
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil { return 0, reply }
	req.Header.Set("Content-Type", "application/json")
	if token != "" { req.Header.Set("Authorization", "QQBot " + token) }
	res, err := client.Do(req)
	if err != nil { return 0, reply }
	defer res.Body.Close()
	if json.NewDecoder(io.LimitReader(res.Body, 64<<10)).Decode(&reply) != nil { reply = gomokuQQReply{} }
	return res.StatusCode, reply
}

func (p *gomokuPushWorker) token(ctx context.Context, auth gomokuPushAuth) string {
	now := time.Now()
	for a, token := range p.tokens {
		if !now.Before(token.until) || (a.appID == auth.appID && a != auth) { delete(p.tokens, a) }
	}
	if token, ok := p.tokens[auth]; ok { return token.value }
	status, r := gomokuQQPost(ctx, p.client, gomokuTokenURL, "", map[string]string{"appId":auth.appID, "clientSecret":auth.secret})
	if !gomokuHTTPSuccess(status) || r.Code != 0 || r.Token == "" || strings.ContainsAny(r.Token, " \t\r\n\x00") { return "" }
	seconds, _ := strconv.ParseInt(strings.Trim(string(r.Expires), "\""), 10, 32)
	if seconds > 7200 { seconds = 7200 }
	if seconds > 60 { p.tokens[auth] = gomokuQQToken{r.Token, now.Add(time.Duration(seconds-60) * time.Second)} }
	return r.Token
}

func gomokuHTTPSuccess(status int) bool { return status >= 200 && status < 300 }

func gomokuQQOutcome(status int, reply gomokuQQReply) string {
	switch {
	case gomokuHTTPSuccess(status) && reply.Code == 0 && reply.ID != "": return "delivered"
	case status == http.StatusTooManyRequests || reply.Code == 22009: return "rate_limited"
	case status == http.StatusUnauthorized || status == http.StatusForbidden: return "access_rejected"
	case status >= 400 && status < 500: return "request_rejected"
	default: return "unconfirmed_no_retry"
	}
}

func gomokuQQMarkdownRejected(status int, reply gomokuQQReply) bool {
	if status != http.StatusBadRequest && status != http.StatusForbidden && status != http.StatusUnprocessableEntity { return false }
	if gomokuQQOutcome(status, reply) == "rate_limited" { return false }
	msg := strings.ToLower(reply.Message)
	if gomokuInterpretReceipt(msg, nil) == gomokuRejectedFormat { return true }
	format := strings.Contains(msg, "markdown") || strings.Contains(msg, "keyboard") || strings.Contains(msg, "按钮")
	return format && (strings.Contains(msg, "invalid") || strings.Contains(msg, "not enabled") || strings.Contains(msg, "not supported") || strings.Contains(msg, "not allowed") || strings.Contains(msg, "不支持") || strings.Contains(msg, "权限") || strings.Contains(msg, "格式"))
}

func (p *gomokuPushWorker) deliver(ctx context.Context, job gomokuPushJob, token string, current func() bool) string {
	endpoint := gomokuGroupURL + job.key.group
	send := func(msg gomokuQQMessage) (int, gomokuQQReply) {
		status, r := gomokuQQPost(ctx, p.client, endpoint+"/messages", token, msg)
		if status == http.StatusUnauthorized { delete(p.tokens, job.auth) }
		return status, r
	}
	if job.kind == gomokuPushCheck {
		if !current() { return "stale_skipped" }
		status, r := send(gomokuQQMessage{Content:gomokuTitle() + "-推送自检\n你收到这条消息，说明当前机器人已成功在本群主动发送。"})
		return gomokuQQOutcome(status, r)
	}
	n := job.notice
	n.brand = gomokuTitle()
	// A board cached before a title change must not be attached to the new heading.
	if job.boardBrand != "" && job.boardBrand != n.brand { job.boardURL = "" }
	if n.game == marketChess {
		n.marketQuietRoster = job.kind == gomokuPushSignup || job.kind == gomokuPushWarning || job.kind == gomokuPushUpdate
	}
	plainText := func() string { return n.titleWith(n.brand) + "\n" + gomokuWithClock(gomokuFormatNotice(n, gomokuQQPlainAt, false), n) }
	timeout := job.kind == gomokuPushTimeout
	warning := job.kind == gomokuPushWarning || job.kind == gomokuPushSignup || job.kind == gomokuPushUpdate || job.kind == gomokuPushMatchPrepare
	if timeout || warning {
		msg := func(notice gomokuNotice, boardURL, keyboard string) gomokuQQMessage {
			if timeout && boardURL == "" && notice.showBoard {
				if notice.game == numberBomb || (notice.game == mineChess && notice.mine.mode == mineDual) {
					notice.text += "\n发送「" + notice.game.words().view + "」可看完整结算图。"
				} else { notice.text += gomokuBoardUnavailable(notice.game) }
			}
			md := gomokuMarkdown(notice, gomokuQQMarkdownAt, "", boardURL)
			return gomokuQQMessage{Type:2, Content:" ", Markdown:map[string]string{"content":md}, Keyboard:json.RawMessage(keyboard)}
		}
		// Reuse the normal in-game keyboard, including each button's permissions.
		// Button delivery does not depend on avatar availability.
		keyboard := gomokuKeyboard(n)
		if !current() { return "stale_skipped" }
		status, r := send(msg(n, job.boardURL, keyboard))
		if !gomokuQQMarkdownRejected(status, r) { return gomokuQQOutcome(status, r) }
		if !gomokuMarkdownUnavailable(r.Message) {
			simple := n
			clear(simple.avatars[:])
			simple.marketBadges = [5]marketBadge{}
			simple.sideBadges = [3]marketBadge{}
			if keyboard != "" || n.avatars != simple.avatars || n.marketBadges != simple.marketBadges || n.sideBadges != simple.sideBadges {
				if !current() { return "stale_skipped" }
				p.audit.record(string(job.kind) + "_markdown_simplified")
				status, r = send(msg(simple, job.boardURL, ""))
				if !gomokuQQMarkdownRejected(status, r) { return gomokuQQOutcome(status, r) }
			}
			if (timeout || n.game == drinkChallenge || n.game == marketChess) && job.boardURL != "" && !gomokuMarkdownUnavailable(r.Message) {
				if !current() { return "stale_skipped" }
				p.audit.record("timeout_markdown_without_board")
				status, r = send(msg(simple, "", ""))
				if !gomokuQQMarkdownRejected(status, r) { return gomokuQQOutcome(status, r) }
			}
		}
		p.audit.record(string(job.kind) + "_markdown_rejected_downgrade")
		if job.boardURL != "" && current() {
			// Upload only. srv_send_msg=false ensures the file request cannot post a message.
			status, r = gomokuQQPost(ctx, p.client, endpoint+"/files", token, map[string]any{"file_type":1, "url":job.boardURL, "srv_send_msg":false})
			if gomokuHTTPSuccess(status) && r.Code == 0 && r.FileInfo != "" && current() {
				status, r = send(gomokuQQMessage{Type:7, Content:plainText(), Media:map[string]string{"file_info":r.FileInfo}})
				if !(status >= 400 && status < 500 && (r.Code == 304082 || r.Code == 304083)) { return gomokuQQOutcome(status, r) }
			} else if status == http.StatusUnauthorized || gomokuQQOutcome(status, r) == "rate_limited" {
				if status == http.StatusUnauthorized { delete(p.tokens, job.auth) }
				return gomokuQQOutcome(status, r)
			}
			p.audit.record("timeout_board_unavailable_downgrade")
		}
	}
	if !current() { return "stale_skipped" }
	text := plainText()
	if job.kind == gomokuPushTimeout && (!isPlaneGame(n.game) || n.showBoard) {
		label := "最终盘面"
		if n.game == drinkChallenge { label = "酒局结果" }
		text += "\n发送「" + n.game.words().view + "」查看" + label + "。"
	}
	status, r := send(gomokuQQMessage{Content:text})
	return gomokuQQOutcome(status, r)
}
