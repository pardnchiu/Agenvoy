package exec

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"

	agentsexecallowskill "github.com/pardnchiu/agenvoy/internal/agents/exec/allow/skill"
	agenttypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	"github.com/pardnchiu/agenvoy/internal/tools/interactive"
)

type modeCtxKey struct{}

var modeMap sync.Map

type modeRun struct {
	sessionID string
	taskHash  atomic.Pointer[string]
	mode      *atomic.Int32
}

func startMode(data ExecuteMeta, sessionID string) int {
	if data.Skill != nil && strings.TrimSpace(data.Skill.Content) != "" && agentsexecallowskill.Match(data.Skill.Name) {
		return agenttypes.MODE_TRUST
	}
	return max(data.Mode, interactive.LoadPendingMode(sessionID, data.PendingTask))
}

func ModeFrom(ctx context.Context) (int, bool) {
	mode, ok := ctx.Value(modeCtxKey{}).(*atomic.Int32)
	if !ok {
		return agenttypes.MODE_SAFE, false
	}
	return int(mode.Load()), true
}

func withMode(ctx context.Context, mode int) (context.Context, *atomic.Int32) {
	if current, ok := ctx.Value(modeCtxKey{}).(*atomic.Int32); ok && mode <= int(current.Load()) {
		return ctx, current
	}
	current := &atomic.Int32{}
	current.Store(int32(mode))
	return context.WithValue(ctx, modeCtxKey{}, current), current
}

func trackMode(sessionID string, mode *atomic.Int32) (*modeRun, func()) {
	run := &modeRun{sessionID: sessionID, mode: mode}
	modeMap.Store(run, struct{}{})
	return run, func() { modeMap.Delete(run) }
}

func (r *modeRun) setTask(taskHash string) {
	r.taskHash.Store(&taskHash)
	interactive.RaisePendingMode(r.sessionID, taskHash, int(r.mode.Load()))
}

func (r *modeRun) raise(mode int) {
	for {
		current := r.mode.Load()
		if int32(mode) <= current || r.mode.CompareAndSwap(current, int32(mode)) {
			break
		}
	}
	if taskHash := r.taskHash.Load(); taskHash != nil {
		interactive.RaisePendingMode(r.sessionID, *taskHash, mode)
	}
}

func RaiseMode(sessionID string, mode int) {
	modeMap.Range(func(key, _ any) bool {
		if run := key.(*modeRun); run.sessionID == sessionID {
			run.raise(mode)
		}
		return true
	})
}
