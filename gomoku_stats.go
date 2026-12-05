package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"go.etcd.io/bbolt"
)

const (
	gomokuStatsName = "gomoku_daily.db"
	// The group bucket sequence stores the game count. The top bit flags
	// pre-upgrade totals, which did not retain the number of games.
	gomokuStatsLegacyBit uint64 = 1 << 63
	chessWinZXB = 2000
	chessLossZXB = 2500
)

var gomokuBeijing = time.FixedZone("Beijing", 8*60*60)
var gomokuStatsUnavailable = errors.New("daily stats unavailable")

type gomokuDailyTotal struct {
	Won, Lost int64 // nonnegative zxb, not real balances
	Nickname string `json:",omitempty"`
	Departed bool `json:",omitempty"`
}

func (t gomokuDailyTotal) net() int64 { return t.Won - t.Lost }

type gomokuStatsRow struct {
	id string
	gomokuDailyTotal
}

// The engine lock serializes stats access and the associated table transitions.
// No SDK or network calls take place while the database is accessed.
type gomokuStatsStore struct {
	db *bbolt.DB
	rolledDay string
	nextPrune time.Time
}

func gomokuStatsDay(t time.Time) string { return t.In(gomokuBeijing).Format(time.DateOnly) }

func gomokuStatsDays(t time.Time) (today, yesterday string) {
	return gomokuStatsDay(t), gomokuStatsDay(t.In(gomokuBeijing).AddDate(0, 0, -1))
}

func gomokuOpenStats(dir string) (*gomokuStatsStore, error) {
	if dir == "" { return nil, gomokuStatsUnavailable }
	if err := os.MkdirAll(dir, 0700); err != nil { return nil, err }
	db, err := bbolt.Open(filepath.Join(dir, gomokuStatsName), 0600, &bbolt.Options{Timeout: 400 * time.Millisecond})
	if err != nil { return nil, err }
	return &gomokuStatsStore{db: db}, nil
}

func (s *gomokuStatsStore) prune(now time.Time) error {
	if s == nil { return nil }
	today, yesterday := gomokuStatsDays(now)
	if s.rolledDay == today || now.Before(s.nextPrune) { return nil }
	err := s.db.Update(func(tx *bbolt.Tx) error {
		var old []string
		if err := tx.ForEach(func(name []byte, _ *bbolt.Bucket) error {
			day := string(name)
			if day != today && day != yesterday && day != string(gomokuLiveBucket) { old = append(old, day) }
			return nil
		}); err != nil { return err }
		for _, day := range old {
			if err := tx.DeleteBucket([]byte(day)); err != nil { return err }
		}
		return nil
	})
	if err != nil { s.nextPrune = now.Add(time.Minute); return err }
	s.rolledDay, s.nextPrune = today, time.Time{}
	return nil
}

// One transaction records all players and counts the game once, including draws.
// Layout: Beijing date / robot ID / group ID / player ID. The game is not a key.
func gomokuRecordRound(tx *bbolt.Tx, key gomokuKey, n gomokuNotice) error {
		day, err := tx.CreateBucketIfNotExists([]byte(gomokuStatsDay(n.at)))
		if err != nil { return err }
		robot, err := day.CreateBucketIfNotExists([]byte(key.robot))
		if err != nil { return err }
		group, err := robot.CreateBucketIfNotExists([]byte(key.group))
		if err != nil { return err }
		seq := group.Sequence()
		if seq == 0 {
			if first, _ := group.Cursor().First(); first != nil {
				seq = gomokuStatsLegacyBit
			}
		}
		if err := group.SetSequence(seq + 1); err != nil { return err }
		round, err := gomokuMakeRound(key.game, n)
		if err != nil { return err }
		for i, player := range round.Players {
			side := i + int(gomokuBlack)
			id := []byte(player.ID)
			var total gomokuDailyTotal
			if raw := group.Get(id); raw != nil {
				if err := json.Unmarshal(raw, &total); err != nil { return err }
			}
			if n.nicknames[side] != "" { total.Nickname = n.nicknames[side] }
			total.Departed = n.departed[side]
			if player.ZXB > 0 { total.Won += player.ZXB } else { total.Lost -= player.ZXB }
			raw, err := json.Marshal(total)
			if err != nil { return err }
			if err := group.Put(id, raw); err != nil { return err }
		}
		return gomokuSaveRound(day, key, seq+1, round)
}

type gomokuDailyReport struct {
	rows []gomokuStatsRow
	games uint64
	legacy bool
}

func (s *gomokuStatsStore) read(key gomokuKey, date string) (gomokuDailyReport, error) {
	var report gomokuDailyReport
	if s == nil { return report, gomokuStatsUnavailable }
	err := s.db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(date))
		for _, id := range [...]string{key.robot, key.group} {
			if b == nil { return nil }
			b = b.Bucket([]byte(id))
		}
		if b == nil { return nil }
		seq := b.Sequence()
		report.games, report.legacy = seq &^ gomokuStatsLegacyBit, seq & gomokuStatsLegacyBit != 0
		return b.ForEach(func(id, raw []byte) error {
			row := gomokuStatsRow{id: string(id)}
			if err := json.Unmarshal(raw, &row.gomokuDailyTotal); err != nil { return err }
			report.rows = append(report.rows, row)
			if seq == 0 { report.legacy = true }
			return nil
		})
	})
	return report, err
}

func (e *gomokuEngine) dailyStats(key gomokuKey, yesterday bool) (string, gomokuDailyReport, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	date, previousDate := gomokuStatsDays(time.Now())
	if yesterday { date = previousDate }
	report, err := e.stats.read(key, date)
	if err != nil { e.audit.record("stats_read_failed") }
	return date, report, err
}

func (e *gomokuEngine) pruneStats(now time.Time) {
	if err := e.stats.prune(now); err != nil { e.audit.record("stats_prune_failed") }
}
