package tui

import (
	"log/slog"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type SessionSelect struct {
	id string
}

func (t TUI) handleCommand(cmd string) (TUI, tea.Cmd, bool) {
	parts := strings.Fields(cmd)
	if strings.HasPrefix(parts[0], "/sched-") {
		return t.commandSchedule(parts)
	}
	switch parts[0] {
	case "/exit", "/quit":
		t.notice = ""
		t.quitting = true
		return t, tea.Quit, true

	case "/clear":
		t.tokens = 0
		t.lastIn = 0
		t.lastContext = 0
		t.lastOut = 0
		t.lastCacheRead = 0
		t.lastCacheCreate = 0
		return t, tea.Sequence(
			tea.ClearScreen,
			tea.Println(headerBlock(t.webuiStatus, t.discordStatus, t.telegramStatus, t.currentSessionID, t.width)),
		), true

	case "/session":
		return t.commandSessions(parts)

	case "/new":
		return t.commandNew(parts)

	case "/skill":
		return t.commandSkills()

	case "/tool":
		return t.commandTool()

	case "/summary":
		return t.commandCompactReset(0)

	case "/compact":
		return t.commandCompactReset(1)

	case "/reset":
		return t.commandCompactReset(2)

	case "/role":
		return t.commandRole()

	case "/model":
		return t.commandModel(parts)

	case "/reasoning", "/dispatch", "/decision", "/image", "/stt", "/tts":
		return t.commandModel([]string{"/model", strings.TrimPrefix(parts[0], "/")})

	case "/mcp":
		return t.commandMcp(parts)

	case "/connector":
		return t.commandMcp([]string{"/mcp", "connector"})

	case "/telegram":
		return t.commandTelegram(parts)

	case "/discord":
		return t.commandDiscord(parts)

	case "/config":
		return t.commandConfig()

	case "/hook":
		return t.commandHook()

	case "/schedule":
		return t.commandScheduleMenu(parts)

	case "/update":
		return t.commandUpdate()

	case "/resume":
		return t.commandHistory()

	case "/log":
		return t.commandLog()

	case "/background":
		return t.commandBackground()

	case "/usage":
		return t.commandUsage()

	case "/key":
		return t.commandKey(parts)

	case "/pending":
		return t.commandPending()

	}
	return t, nil, false
}

func (t TUI) commandHistory() (TUI, tea.Cmd, bool) {
	sid := strings.TrimSpace(t.currentSessionID)
	if sid == "" {
		slog.Debug("tui: no active session")
		return t, nil, true
	}
	seq := []tea.Cmd{
		tea.ClearScreen,
		tea.Println(headerBlock(t.webuiStatus, t.discordStatus, t.telegramStatus, t.currentSessionID, t.width)),
	}
	tail := loadSessionTail(sid, t.width, t.cwd, true)
	if len(tail) == 0 {
		slog.Debug("tui: no history yet", slog.String("session", sid))
	}
	seq = append(seq, tail...)
	return t, tea.Sequence(seq...), true
}
