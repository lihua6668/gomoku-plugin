package main

import "time"

const (
	gomokuJoinTime = 3 * time.Minute
	gomokuTurnTime = 100 * time.Second
	gomokuIdleTime = 10 * time.Minute
)

func (e *gomokuEngine) start(dir string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.rooms != nil { return }
	e.rooms = make(map[gomokuKey]*gomokuRoom)
	e.specRequests = make(map[gomokuKey]boardSpecRequest)
	e.stop, e.done = make(chan struct{}), make(chan struct{})
	e.audit = gomokuStartAudit(dir)
	var err error
	e.access, err = gomokuOpenAccess(dir, time.Now())
	if err != nil { e.audit.record("group_access_open_failed") }
	e.planeDB, err = planeOpenMatchDB(dir)
	if err != nil { e.audit.record("plane_match_db_open_failed") }
	e.stats, err = gomokuOpenStats(dir)
	if err != nil { e.audit.record("stats_open_failed") }
	e.restoreTables()
	e.pruneStats(time.Now())
	e.push = e.startPush(e.audit)
	go e.clock(e.stop, e.done)
}

func (e *gomokuEngine) close() {
	e.mu.Lock()
	if e.rooms == nil { e.mu.Unlock(); return }
	e.checkpointTables(time.Now(),true)
	for _, r := range e.rooms {
		if r.table != nil { r.table.stopPendingPush() }
	}
	e.rooms = nil
	e.specRequests = nil
	if s := e.access; s != nil {
		for _, g := range s.groups { if g.cancel != nil { g.cancel() } }
		if err := s.db.Close(); err != nil { e.audit.record("group_access_close_failed") }
		e.access = nil
	}
 e.planeDrafts=nil
 if e.planeDB!=nil { _=e.planeDB.Close(); e.planeDB=nil }
	close(e.stop)
	done, audit, push := e.done, e.audit, e.push
	e.stop, e.done, e.audit, e.push = nil, nil, nil, nil
	if e.stats != nil {
		if err := e.stats.db.Close(); err != nil { audit.record("stats_close_failed") }
		e.stats = nil
	}
	push.cancel()
	e.mu.Unlock()
	<-done
	<-push.done
	if audit != nil { audit.close() }
}

func (e *gomokuEngine) clock(stop, done chan struct{}) {
	defer close(done)
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-stop: return
		case <-ticker.C:
			e.mu.Lock()
			if e.stop == stop {
				now := time.Now()
				e.pruneStats(now)
				for key, r := range e.rooms {
					e.advance(key, r, now)
					if r.table == nil && r.recent(now).text == "" { delete(e.rooms, key) }
				}
				for key, request := range e.specRequests {
					if !now.Before(request.expires) && e.groupPushContext(key)!=nil {
						e.changeTables(key,func(){delete(e.specRequests,key)})
					}
				}
				e.checkpointTables(now,false)
    for key,draft:=range e.planeDrafts {if !now.Before(draft.expires){delete(e.planeDrafts,key)}}
				for key, check := range e.push.checks {
					if !now.Before(check.at.Add(gomokuRecentTime)) { delete(e.push.checks, key) }
				}
			}
			e.mu.Unlock()
		}
	}
}

// Both the ticker and command path check deadlines under the same lock.
// State transitions and enqueueing are atomic; no network calls use this lock.
func (e *gomokuEngine) advance(key gomokuKey, r *gomokuRoom, now time.Time) bool {
	t:=r.table
	if t==nil || e.groupPushContext(key)==nil || !t.timerDue(now){return true}
	return e.changeTables(key,func(){e.advanceLocked(key,r,now)})
}

// Avoid copying and comparing game histories on each idle ticker pass.
func (t *gomokuTable) timerDue(now time.Time)bool{
 due:=func(at time.Time)bool{return !at.IsZero()&&!now.Before(at)}
 warned:=func(n uint8)bool{_,ok:=gomokuReminderDue(t.deadline,now,&n);return ok}
 if !t.running(){return due(t.deadline)||(t.game!=planeMatchChess||t.match.phase==matchSignup)&&warned(t.signupWarned)}
 if t.plane.deploying{return due(t.deadline)||t.game==planeMatchChess&&t.match.phase==matchPrepare&&warned(t.match.prepareWarned)}
 if t.game==flightChess && t.flight.auto[t.turn]{return due(t.flightAutoAt)}
 if t.game==marketChess {
  if t.market.phase==marketAuction {return due(t.deadline)}
  if t.market.phase==marketRentRescue {return due(t.deadline)||warned(t.warned)}
  if t.market.trade.buyer!=0 && due(t.market.trade.until) {return true}
  if t.market.player[t.turn].auto {return due(t.marketAutoAt)}
 }
 if t.weiqi.scoring{return due(t.idleAt)}
 return due(t.deadline)||due(t.idleAt)||!t.deadline.IsZero()&&warned(t.warned)
}

func (e *gomokuEngine) advanceLocked(key gomokuKey, r *gomokuRoom, now time.Time) {
	t := r.table
	if !t.running() {
		if !now.Before(t.deadline) {
			text := "报名满 3 分钟未凑齐两人，已自动解散，不结算。"
			if t.game == flightChess || t.game == marketChess || t.game == numberBomb { text = "报名满 3 分钟仍未开局，已自动解散，不结算。" }
			if t.game == drinkChallenge { text = "三分钟无人赴约，酒席已撤，不结算。" }
   if t.game==planeMatchChess {text="选项或报名时限已到，比赛已解散，不结算。"}
			r.finish(now, text, gomokuEmpty)
			e.audit.record("signup_expired")
			return
		}
		if t.game != planeMatchChess || t.match.phase == matchSignup {
			expires, due := gomokuReminderDue(t.deadline, now, &t.signupWarned)
			if start, ok := t.signupStartCommand(); due && (ok || t.signupOpen()) {
				n := t.newSignupReminder(start, ok)
				e.enqueueTimer(gomokuPushJob{kind:gomokuPushSignup, key:key, auth:t.pushAuth, notice:n, expires:expires})
			}
		}
		return
	}
	if isPlaneGame(t.game) && t.plane.deploying {
		if !now.Before(t.deadline) {
   text:="布阵满 3 分钟仍未就绪，已解散，不结算。"
   if t.game==planeMatchChess{text="私聊配题或布阵超时，比赛已解散，不结算。"}
			n := r.finish(now,text, gomokuEmpty)
			e.enqueueTimer(gomokuPushJob{kind:gomokuPushTimeout,key:key,auth:t.pushAuth,notice:n,expires:now.Add(30*time.Second)})
		} else if t.game == planeMatchChess && t.match.phase == matchPrepare {
			if expires, due := gomokuReminderDue(t.deadline, now, &t.match.prepareWarned); due {
				n := t.notice("")
				n.matchPrepareReminder = true
				if planeMatchPending(n) != 0 {
					e.enqueueTimer(gomokuPushJob{kind:gomokuPushMatchPrepare, key:key, auth:t.pushAuth, notice:n, expires:expires})
				}
			}
		}
		return
	}
	if t.game == flightChess && e.advanceFlight(key, r, now) { return }
	if t.game == marketChess { e.advanceMarket(key,r,now); return }
	if t.weiqi.scoring {
		if !now.Before(t.idleAt) {
			r.finish(now, "围棋数子 10 分钟未推进，已弃局，不结算。", gomokuEmpty)
			e.audit.record("scoring_expired")
		}
		return
	}
	if !t.deadline.IsZero() && !now.Before(t.deadline) {
		text := t.game.sideName(t.turn)+"方"+t.game.words().moveName+"超时，判负。"
		url := t.pushBoardURL
		if isPlaneGame(t.game) {
			text = planeSideName(t.turn)+" 攻击超时，判负。"
			url = "" // This cached board predates the reveal; the push carries the head coordinates instead.
		}
		if t.game == mineChess && t.mine.mode == mineDual {
			url = "" // The cached live image hides mines. 查看扫雷 renders the final snapshot.
		}
		if t.game == drinkChallenge { text, url = "灯影渐斜，酒约已过时。", t.drink.banquetURL }
		winner := t.turn.other()
		if t.game == numberBomb { text, url, winner = "本手猜数字超时，判负。", "", gomokuEmpty }
		n := e.settle(key, r, now, text, winner)
		e.enqueueTimer(gomokuPushJob{kind:gomokuPushTimeout, key:key, auth:t.pushAuth, notice:n, boardURL:url, boardBrand:t.pushBoardBrand, expires:now.Add(30*time.Second)})
		return
	}
	if !t.idleAt.IsZero() && !now.Before(t.idleAt) {
		r.finish(now, "连续 10 分钟没有有效走棋，已弃局，不结算。", gomokuEmpty)
		e.audit.record("idle_expired")
		return
	}
	if t.deadline.IsZero() { return }
	if expires, due := gomokuReminderDue(t.deadline, now, &t.warned); due {
		n := t.notice("计时提醒。")
		if t.game == numberBomb { n.showBoard = false }
		var url string
		if t.game == drinkChallenge { url = t.pushBoardURL }
		e.enqueueTimer(gomokuPushJob{kind:gomokuPushWarning, key:key, auth:t.pushAuth, notice:n, boardURL:url, expires:expires})
	}
}

// Consume crossed thresholds once. After a delayed scan, only the current interval is eligible.
func gomokuReminderDue(deadline, now time.Time, consumed *uint8) (time.Time, bool) {
	thresholds := [...]time.Duration{60*time.Second, 40*time.Second, 20*time.Second}
	before := *consumed
	for int(*consumed) < len(thresholds) && !now.Before(deadline.Add(-thresholds[*consumed])) { (*consumed)++ }
	if before == *consumed { return time.Time{}, false }
	if int(*consumed) < len(thresholds) { return deadline.Add(-thresholds[*consumed]), true }
	return deadline, true
}
func (e *gomokuEngine) enqueueTimer(job gomokuPushJob) {
	if c:=e.tableChange;c!=nil{c.jobs=append(c.jobs,job);return}
	job.groupCtx = e.groupPushContext(job.key)
	if job.groupCtx == nil { return }
	switch {
	case !gomokuQQID(job.key.group):
		e.audit.record(string(job.kind) + "_group_id_unavailable")
	case !job.auth.valid():
		e.audit.record(string(job.kind) + "_auth_unavailable")
	default:
		if job.kind == gomokuPushWarning || job.kind == gomokuPushSignup || job.kind == gomokuPushUpdate || job.kind == gomokuPushMatchPrepare {
			r := e.rooms[job.key]
			if r == nil || r.table == nil { return }
			job.tableCtx = r.table.pendingPushContext()
		}
		e.push.enqueue(job)
	}
}
