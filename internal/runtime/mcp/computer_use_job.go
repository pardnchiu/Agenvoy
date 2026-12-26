package mcp

import (
	"context"
	"log/slog"
	goruntime "runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/pardnchiu/go-pkg/utils/msg"
)

const (
	STEP_DOWNLOAD = "download"
	STEP_INSTALL  = "install"
	STEP_CONNECT  = "connect"

	COMPUTER_USE_GRANT = "cua-driver permissions grant"

	COMPUTER_USE_TIMEOUT   = 10 * time.Minute
	MAX_COMPUTER_USE_LINES = 8
)

type ComputerUseState struct {
	Supported bool     `json:"supported"`
	Enabled   bool     `json:"enabled"`
	Busy      bool     `json:"busy"`
	Step      string   `json:"step,omitempty"`
	Detail    string   `json:"detail,omitempty"`
	Lines     []string `json:"lines"`
	Elapsed   int      `json:"elapsed"`
	Error     string   `json:"error,omitempty"`
	Grant     string   `json:"grant_command,omitempty"`
}

type computerUseProgress struct {
	mu      sync.Mutex
	busy    bool
	step    string
	detail  string
	lines   []string
	started time.Time
	ended   time.Time
	err     string
}

var (
	ErrComputerUseBusy = msg.New(msg.Conflict, "computer use", "another enable or disable is in progress")

	computerUse computerUseProgress
)

func (p *computerUseProgress) begin() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.busy {
		return false
	}
	p.busy, p.step, p.detail, p.lines, p.err = true, "", "", nil, ""
	p.started, p.ended = time.Now(), time.Time{}
	return true
}

func (p *computerUseProgress) end(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.busy, p.ended = false, time.Now()
	if err != nil {
		p.err = err.Error()
	}
}

func (p *computerUseProgress) setStep(step string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.step, p.detail = step, ""
}

func (p *computerUseProgress) setDetail(detail string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.detail = detail
}

func (p *computerUseProgress) add(text string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for line := range strings.SplitSeq(text, "\n") {
		if line = strings.TrimSpace(line); line != "" {
			p.lines = append(p.lines, line)
		}
	}
	p.lines = slices.Clone(p.lines[max(len(p.lines)-MAX_COMPUTER_USE_LINES, 0):])
}

func ComputerUseStatus() ComputerUseState {
	state := ComputerUseState{Supported: ComputerUseSupported(), Enabled: ComputerUseEnabled()}
	if state.Enabled && goruntime.GOOS == "darwin" {
		state.Grant = COMPUTER_USE_GRANT
	}
	p := &computerUse
	p.mu.Lock()
	defer p.mu.Unlock()
	state.Busy, state.Step, state.Detail, state.Error = p.busy, p.step, p.detail, p.err
	state.Lines = append([]string{}, p.lines...)
	switch {
	case p.busy:
		state.Elapsed = int(time.Since(p.started).Seconds())
	case !p.ended.IsZero():
		state.Elapsed = int(p.ended.Sub(p.started).Seconds())
	}
	return state
}

func SetComputerUse(enable bool) error {
	if !ComputerUseSupported() {
		return msg.New(msg.Invalid, "computer use", "not supported on %s", platformName())
	}
	if !computerUse.begin() {
		return ErrComputerUseBusy
	}
	if !enable {
		err := DisableComputerUse()
		if m := Manager(); err == nil && m != nil {
			m.Disconnect(COMPUTER_USE_SERVER)
		}
		computerUse.end(nil)
		return err
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), COMPUTER_USE_TIMEOUT)
		defer cancel()
		err := connectComputerUse(ctx)
		if err != nil {
			slog.Warn("[Internal] computer use: enable",
				slog.String("error", err.Error()))
		}
		computerUse.end(err)
	}()
	return nil
}

func connectComputerUse(ctx context.Context) error {
	if err := EnableComputerUse(ctx); err != nil {
		return err
	}
	m := Manager()
	if m == nil {
		return nil
	}
	computerUse.setStep(STEP_CONNECT)
	return m.ReconnectServer(ctx, COMPUTER_USE_SERVER)
}
