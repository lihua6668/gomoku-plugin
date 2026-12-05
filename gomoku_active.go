package main

import (
	"context"
	"net/http"
	"strings"
	"time"
)

type gomokuPushKind string

const (
	gomokuPushWarning gomokuPushKind = "warning"
	gomokuPushSignup gomokuPushKind = "signup"
	gomokuPushTimeout gomokuPushKind = "timeout"
	gomokuPushUpdate gomokuPushKind = "flight_update"
	gomokuPushCheck gomokuPushKind = "push_check"
	gomokuPushMatchPrepare gomokuPushKind = "plane_match_prepare"
	gomokuPushCheckInterval = time.Minute
)

type gomokuPushJob struct {
	kind gomokuPushKind
	key gomokuKey
	auth gomokuPushAuth
	notice gomokuNotice
	boardURL string
	boardBrand string // applied only to artworks with a dynamic title
	expires time.Time
	tableCtx context.Context // only reminders and updates from a live table
	groupCtx context.Context // invalidates every job when its group closes
}

type gomokuPushCheckState struct {
	at time.Time
	outcome string
}

// Only the HTTP worker consumes this bounded queue. No Bee API call runs here.
type gomokuPushWorker struct {
	queue chan gomokuPushJob
	cancel context.CancelFunc
	done chan struct{}
	client *http.Client
	tokens map[gomokuPushAuth]gomokuQQToken
	audit *gomokuAudit
	checks map[gomokuKey]gomokuPushCheckState // guarded by the engine mutex
}

func (e *gomokuEngine) startPush(audit *gomokuAudit) *gomokuPushWorker {
	ctx, cancel := context.WithCancel(context.Background())
	client := &http.Client{
		Timeout: 6 * time.Second,
		Transport: http.DefaultTransport.(*http.Transport).Clone(),
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse },
	}
	p := &gomokuPushWorker{
		queue: make(chan gomokuPushJob, 32), cancel: cancel, done: make(chan struct{}),
		client: client, tokens: make(map[gomokuPushAuth]gomokuQQToken), audit: audit,
		checks: make(map[gomokuKey]gomokuPushCheckState),
	}
	go func() {
		defer close(p.done)
		defer client.CloseIdleConnections()
		for {
			select {
			case <-ctx.Done(): return
			case job := <-p.queue:
				if ctx.Err() != nil { return }
				outcome := p.runJob(ctx, e, job)
				p.audit.record(string(job.kind) + "_" + outcome)
				if job.kind == gomokuPushCheck {
					e.mu.Lock()
					if e.push == p && job.groupCtx == e.groupPushContext(job.key) {
						state := p.checks[job.key]
						state.outcome = outcome
						p.checks[job.key] = state
					}
					e.mu.Unlock()
				}
			}
		}
	}()
	return p
}

// Caller holds the engine mutex. A full queue never blocks a game or a callback.
func (p *gomokuPushWorker) enqueue(job gomokuPushJob) bool {
	if p == nil || job.groupCtx == nil || job.groupCtx.Err() != nil || !job.auth.valid() || !gomokuQQID(job.key.group) { return false }
	select {
	case p.queue <- job: return true
	default:
		p.audit.record(string(job.kind) + "_queue_full")
		return false
	}
}

func (e *gomokuEngine) warningCurrent(p *gomokuPushWorker, job gomokuPushJob) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.push != p || !time.Now().Before(job.expires) { return false }
	r := e.rooms[job.key]
	if r == nil || r.table == nil || r.table.lobbyID != job.notice.lobbyID || !r.table.deadline.Equal(job.notice.deadline) { return false }
	t := r.table
	if job.kind == gomokuPushMatchPrepare {
		pending := planeMatchPending(t.notice(""))
		return pending != 0 && pending == planeMatchPending(job.notice)
	}
	if isPlaneGame(job.key.game) && job.kind == gomokuPushUpdate {
		return !t.plane.deploying && t.turn == job.notice.next && t.plane.public.moves == job.notice.plane.moves
	}
	if job.kind == gomokuPushSignup {
		start, ok := t.signupStartCommand()
		return t.lobbyID == job.notice.lobbyID && t.signupOpen() == job.notice.signupCanJoin && ok == (job.notice.signupStart != "") && (!ok || start == job.notice.signupStart)
	}
	if t.game==marketChess {
		prior:=&job.notice.market
		if t.market.phase!=prior.phase || t.market.offer!=prior.offer || t.market.trade!=prior.trade || t.market.bid!=prior.bid {return false}
		if t.market.phase==marketRentRescue && t.market.player[t.turn].cash!=prior.player[t.turn].cash {return false}
		// Drop any push carrying an image superseded by an asset operation.
		if job.boardURL!="" && t.pushBoardURL!=job.boardURL {return false}
	}
	return t.turn == job.notice.next && (t.game != flightChess || t.flight.dice == job.notice.flight.dice)
}

func (p *gomokuPushWorker) runJob(ctx context.Context, e *gomokuEngine, job gomokuPushJob) string {
	ctx, cancel := context.WithDeadline(ctx, job.expires)
	defer cancel()
	if job.groupCtx == nil || job.groupCtx.Err() != nil { return "stale_skipped" }
	stopGroup := context.AfterFunc(job.groupCtx, cancel)
	defer stopGroup()
	if job.tableCtx != nil {
		if job.tableCtx.Err() != nil { return "stale_skipped" }
		stop := context.AfterFunc(job.tableCtx, cancel)
		defer stop()
	}
	current := func() bool {
		if ctx.Err() != nil || job.groupCtx.Err() != nil || (job.tableCtx != nil && job.tableCtx.Err() != nil) { return false }
		if job.kind == gomokuPushWarning || job.kind == gomokuPushSignup || job.kind == gomokuPushMatchPrepare || (job.kind == gomokuPushUpdate && (job.key.game == marketChess || isPlaneGame(job.key.game))) { return e.warningCurrent(p, job) }
		return true
	}
	refresh := func() bool {
		var n gomokuNotice
		var ok bool
		switch job.kind {
		case gomokuPushMatchPrepare: n, ok = e.planeMatchReminderNotice(p, job)
		case gomokuPushSignup: n, ok = e.signupReminderNotice(p, job)
		default: return true
		}
		if ok { job.notice = n }
		return ok
	}
	if !refresh() || !current() { return "stale_skipped" }
	token := p.token(ctx, job.auth)
	if !refresh() { return "stale_skipped" }
	if !current() { return "stale_skipped" }
	if token == "" { return "auth_unavailable" }
	return p.deliver(ctx, job, token, current)
}

// Read credentials only in a fresh Bee callback. Never retain the Bee context.
func gomokuReadPushAuth(bee *BeeAPI) gomokuPushAuth {
	appID, err := bee.ctx.GetRobotAppID()
	appID = strings.TrimSpace(appID)
	if err != nil || !gomokuQQID(appID) { return gomokuPushAuth{} }
	secret, err := bee.ctx.GetRobotSecret()
	secret = strings.TrimSpace(secret)
	if err != nil || len(secret) > 512 || !gomokuSafeFragment(secret) { return gomokuPushAuth{} }
	return gomokuPushAuth{appID:appID, secret:secret}
}

func (e *gomokuEngine) attachSnapshot(key gomokuKey, n gomokuNotice, auth gomokuPushAuth, boardURL string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	r := e.rooms[key]
	if r == nil || r.table == nil || r.table.lobbyID != n.lobbyID || !r.table.deadline.Equal(n.deadline) { return }
	t := r.table
	waitingSignup := n.stage == gomokuWaiting
	if waitingSignup {
		// A join can change the count while a callback is obtaining auth or avatars.
		if t.running() || t.players[gomokuBlack] != n.players[gomokuBlack] { return }
	} else if key.game == flightChess && (t.flight != n.flight || t.turn != n.next) { return }
	if key.game == weiqiChess && t.weiqi != n.weiqi { return }
	for side := gomokuBlack; int(side) < len(n.players); side++ {
		if t.players[side] == n.players[side] && n.avatars[side] != "" { t.avatars[side] = n.avatars[side] }
	}
	if isPlaneGame(key.game) || key.game == mineChess {
		for s := gomokuBlack; s <= gomokuWhite; s++ {
			if b := n.sideBadges[s]; b.url != "" && b.refresh.After(t.sideBadges[s].refresh) && t.players[s] == n.players[s] { t.sideBadges[s] = b }
		}
	}
	if key.game == marketChess {
		for s := gomokuBlack; int(s) < len(n.marketBadges); s++ {
			if b := n.marketBadges[s]; b.url != "" && b.refresh.After(t.marketBadges[s].refresh) && t.players[s] == n.players[s] { t.marketBadges[s] = b }
		}
		if n.stage == gomokuPlaying && (t.market != n.market || t.turn != n.next) { return }
	}
	if (waitingSignup || t.running()) && auth.valid() { t.pushAuth = auth }
	if boardURL != "" {
		if t.running() {
			t.pushBoardURL, t.pushBoardBrand = boardURL, ""
			if key.game == flightChess || key.game == marketChess { t.pushBoardBrand = n.brand }
		}
		if key.game == drinkChallenge && n.drink.cups == 0 { t.drink.banquetURL = boardURL }
	}
}

func gomokuCheckGroupPush(bee *BeeAPI, key gomokuKey) {
	identity, err := bee.GetGroupMessageSenderIdentity(key.robot)
	var text string
	switch {
	case err != nil:
		gomoku.log("push_check_identity_unavailable")
		text = "无法确认当前发送者的身份，本次不执行推送自检。"
	case identity != 1 && identity != 2:
		text = "只有群主或群管理员可以使用「推送自检」。"
	case !gomokuQQID(key.group):
		gomoku.log("push_check_group_id_unavailable")
		text = "当前群标识不适用于 QQ 主动群发，本次未尝试。"
	default:
		text = gomoku.queuePushCheck(key, gomokuReadPushAuth(bee)) + "\n本条是指令回复。日志：插件数据目录\\" + gomokuLogName
	}
	gomokuSendPlain(bee, key.group, gomokuTitle() + "-推送自检\n" + text, "", freeGomoku)
}

func (e *gomokuEngine) queuePushCheck(key gomokuKey, auth gomokuPushAuth) string {
	e.mu.Lock()
	defer e.mu.Unlock()
	p := e.push
	groupCtx := e.groupPushContext(key)
	if p == nil || groupCtx == nil { return "插件未启用，本次未发送测试推送。" }
	if !auth.valid() {
		p.audit.record("push_check_auth_unavailable")
		return "服务器未返回可用的机器人凭据，本次未尝试主动发送。"
	}
	now := time.Now()
	previous, found := p.checks[key]
	if found && now.Before(previous.at.Add(gomokuPushCheckInterval)) {
		return gomokuPushCheckSummary(previous.outcome) + "\n同群 60 秒内不会重复发送测试推送。"
	}
	if !p.enqueue(gomokuPushJob{kind:gomokuPushCheck, key:key, auth:auth, expires:now.Add(30*time.Second), groupCtx:groupCtx}) {
		return "推送队列已满，本次未发送测试推送，请稍后再试。"
	}
	p.checks[key] = gomokuPushCheckState{at:now}
	text := "已排入主动推送测试。成功时本群会收到一条单独的测试消息。"
	if found { text += "\n" + gomokuPushCheckSummary(previous.outcome) }
	return text
}

func gomokuPushCheckSummary(outcome string) string {
	switch outcome {
	case "": return "上次测试还在处理中。"
	case "delivered": return "上次测试：QQ 接口返回了消息 ID。"
	case "rate_limited": return "上次测试：QQ 接口限流或额度用完。"
	case "access_rejected": return "上次测试：QQ 接口拒绝访问，请检查机器人权限。"
	case "auth_unavailable": return "上次测试：未能取得 QQ 接口访问凭证。"
	case "request_rejected": return "上次测试：QQ 接口拒绝了主动发送请求。"
	case "stale_skipped": return "上次测试：推送任务超时。"
	default: return "上次测试：未确认送达，未自动重发。"
	}
}
