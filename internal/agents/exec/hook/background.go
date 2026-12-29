package hook

import (
	"context"
	"log/slog"
	"sync"
	"time"
)

type backgroundHooks struct {
	mu      sync.Mutex
	stop    context.Context
	cancel  context.CancelFunc
	running int
	idle    chan struct{}
}

var background = newBackgroundHooks()

func newBackgroundHooks() *backgroundHooks {
	stop, cancel := context.WithCancel(context.Background())
	idle := make(chan struct{})
	close(idle)
	return &backgroundHooks{stop: stop, cancel: cancel, idle: idle}
}

func (b *backgroundHooks) begin() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.stop.Err() != nil {
		return false
	}
	if b.running == 0 {
		b.idle = make(chan struct{})
	}
	b.running++
	return true
}

func (b *backgroundHooks) end() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.running--
	if b.running == 0 {
		close(b.idle)
	}
}

func (b *backgroundHooks) done() <-chan struct{} {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.idle
}

func (b *backgroundHooks) close() {
	b.mu.Lock()
	b.cancel()
	b.mu.Unlock()
	<-b.done()
}

func RunBackground(ctx context.Context, scriptDic map[string]Script, state State, meta Meta) {
	if _, ok := scriptDic[hookStateKey[state]]; !ok {
		return
	}
	meta.Events = nil
	details := []any{"session", meta.SessionID, "task_hash", meta.TaskHash}
	group := background
	if !group.begin() {
		slog.Debug("hook "+state.String()+": not started, shutting down", details...)
		return
	}
	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	release := context.AfterFunc(group.stop, cancel)
	go func() {
		defer group.end()
		defer cancel()
		defer release()
		slog.Debug("hook "+state.String()+": started", details...)
		start := time.Now()
		pass, message := Run(ctx, scriptDic, state, meta)
		slog.Debug("hook "+state.String()+": ended", append(details, "pass", pass, "message", message, "duration", time.Since(start).String())...)
	}()
}

func Wait(ctx context.Context) {
	select {
	case <-background.done():
	case <-ctx.Done():
		StopBackground()
	}
}

func StopBackground() {
	background.close()
}
