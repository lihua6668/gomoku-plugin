package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const gomokuLogName = "gomoku_push.log"

// Log fixed event labels and optional numeric timings only: no IDs, bodies, API receipts or credentials.
type gomokuAudit struct {
	queue chan string
	done chan struct{}
}

func gomokuStartAudit(dir string) *gomokuAudit {
	if dir == "" { return nil }
	a := &gomokuAudit{make(chan string, 64), make(chan struct{})}
	go func() {
		defer close(a.done)
		path := filepath.Join(dir, gomokuLogName)
		for label := range a.queue {
			if err := os.MkdirAll(dir, 0700); err != nil { continue }
			flags := os.O_WRONLY | os.O_CREATE | os.O_APPEND
			if info, err := os.Stat(path); err == nil && info.Size() >= 512*1024 { flags |= os.O_TRUNC }
			f, err := os.OpenFile(path, flags, 0600)
			if err != nil { continue }
			_, _ = fmt.Fprintf(f, "%s %s\n", time.Now().Format(time.RFC3339), label)
			_ = f.Close()
		}
	}()
	return a
}

func (a *gomokuAudit) record(label string) {
	if a == nil { return }
	select { case a.queue <- label: default: }
}

func (a *gomokuAudit) close() {
	close(a.queue)
	<-a.done
}

func (e *gomokuEngine) log(label string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.audit.record(label)
}
