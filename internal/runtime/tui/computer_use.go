package tui

import (
	"fmt"
	goruntime "runtime"
	"slices"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
)

const (
	COMPUTER_USE_TITLE      = "Computer use"
	COMPUTER_USE_PERMISSION = "run `" + mcp.COMPUTER_USE_GRANT + "` and allow Accessibility and Screen Recording for CuaDriver"
)

type ComputerUseLoaded struct {
	state mcp.ComputerUseState
	err   error
	poll  bool
}

type ComputerUsePick struct {
	action string
}

func loadComputerUse(action string, poll bool) tea.Msg {
	result, err := ipcClient.Load().MCP(action, "")
	loaded := ComputerUseLoaded{err: err, poll: poll}
	if err == nil && result.ComputerUse != nil {
		loaded.state = *result.ComputerUse
	}
	return loaded
}

func requestComputerUse(action string) tea.Cmd {
	if !mcp.ComputerUseSupported() {
		return nil
	}
	return func() tea.Msg { return loadComputerUse(action, false) }
}

func pollComputerUse() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return loadComputerUse("computer_use", true) })
}

func (t TUI) selectComputerUse() (TUI, tea.Cmd) {
	switch {
	case !mcp.ComputerUseSupported():
		return t.openConfig(configComputer), nil
	case t.computerUse.Busy || t.computerUse.Error != "":
		return t.openComputerUse(), requestComputerUse("computer_use")
	case mcp.ComputerUseEnabled():
		return t.openConfig(configComputer), requestComputerUse("computer_use_disable")
	}
	return t.startComputerUse()
}

func (t TUI) runComputerUsePick(action string) (TUI, tea.Cmd) {
	if action == "computer_use_disable" {
		return t.openConfig(configComputer), requestComputerUse(action)
	}
	return t.startComputerUse()
}

func (t TUI) startComputerUse() (TUI, tea.Cmd) {
	t.computerUse = mcp.ComputerUseState{Supported: true, Busy: true}
	return t.openComputerUse(), requestComputerUse("computer_use_enable")
}

func (t TUI) openComputerUse() TUI {
	p := &Popup{
		kind:      popupSingleSelect,
		title:     COMPUTER_USE_TITLE,
		onConfirm: func(chosen string) any { return ComputerUsePick{action: chosen} },
	}
	p.showComputerUse(t.computerUse)
	t.popup = p
	return t
}

func (p *Popup) showComputerUse(state mcp.ComputerUseState) {
	elapsed := fmt.Sprintf("%d:%02d", state.Elapsed/60, state.Elapsed%60)
	p.options, p.values, p.readOnly, p.cursor = nil, nil, true, 0
	p.styledLines = nil
	switch {
	case state.Busy:
		label := map[string]string{
			mcp.STEP_DOWNLOAD: "downloading CuaDriver...",
			mcp.STEP_INSTALL:  "installing CuaDriver...",
			mcp.STEP_CONNECT:  "connecting...",
		}[state.Step]
		if label == "" {
			label = "preparing..."
		}
		if state.Detail != "" {
			label += "  " + state.Detail
		}
		p.styledLines = append(p.styledLines, warnStyle.Render(label)+hintStyle.Render("  "+elapsed))
	case state.Error != "":
		p.styledLines = append(p.styledLines, errorStyle.Render("failed: "+state.Error))
		p.options, p.values, p.readOnly = []string{"Retry"}, []string{"computer_use_enable"}, false
		if state.Enabled {
			p.options, p.values = append(p.options, "Disable"), append(p.values, "computer_use_disable")
		}
	case state.Enabled:
		p.styledLines = append(p.styledLines, okayStyle.Render("enabled")+hintStyle.Render("  "+elapsed))
		if goruntime.GOOS == "darwin" {
			p.styledLines = append(p.styledLines, warnStyle.Render(COMPUTER_USE_PERMISSION))
		}
	default:
		p.styledLines = append(p.styledLines, hintStyle.Render("disabled"))
	}
	if len(state.Lines) > 0 {
		p.styledLines = append(p.styledLines, "")
	}
	for _, line := range state.Lines {
		p.styledLines = append(p.styledLines, hintStyle.Render(line))
	}
	if state.Busy {
		p.styledLines = append(p.styledLines, "", hintStyle.Render("you can close this; it keeps running in the background"))
	}
}

func (t TUI) runComputerUseLoaded(msg ComputerUseLoaded) (TUI, tea.Cmd) {
	if msg.poll {
		t.computerUsePolling = false
	}
	before := t.computerUse
	t.computerUse = msg.state
	if msg.err != nil {
		t.computerUse = mcp.ComputerUseState{Error: msg.err.Error()}
	}

	shown := false
	for p := t.popup; p != nil; p = p.back {
		switch p.title {
		case COMPUTER_USE_TITLE:
			p.showComputerUse(t.computerUse)
			shown = shown || p == t.popup
		case "/config":
			t.refreshConfigRows(p)
			shown = shown || p == t.popup
		}
	}

	if t.computerUse.Busy {
		if t.computerUsePolling {
			return t, nil
		}
		t.computerUsePolling = true
		return t, pollComputerUse()
	}
	if !before.Busy || shown {
		return t, nil
	}
	if t.computerUse.Error != "" {
		return t, notice(msgError("computer use: "+t.computerUse.Error) + "\n")
	}
	text := "computer use enabled"
	if goruntime.GOOS == "darwin" {
		text += ": " + COMPUTER_USE_PERMISSION
	}
	return t, notice(msgWarn(text) + "\n")
}

func (t TUI) refreshConfigRows(p *Popup) {
	fresh := t.openConfig("").popup
	update := func(options, values []string) []string {
		next := slices.Clone(options)
		for i, value := range values {
			if j := slices.Index(fresh.allValues, value); j >= 0 && i < len(next) {
				next[i] = fresh.allOptions[j]
			}
		}
		return next
	}
	p.options = update(p.options, p.values)
	p.allOptions = update(p.allOptions, p.allValues)
}
