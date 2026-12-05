package tui

import (
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/session"
	configbot "github.com/pardnchiu/agenvoy/internal/session/config/bot"
	"github.com/pardnchiu/agenvoy/internal/utils"
)

type SessionNewPromptSubmit struct {
	name string
	body string
}

type SessionNewCustomSubmit struct {
	name string
}

func (t TUI) commandNew(parts []string) (TUI, tea.Cmd, bool) {
	if len(parts) >= 2 {
		name := strings.TrimSpace(strings.Join(parts[1:], " "))
		next, cmd := t.showNewPromptPicker(name)
		return next, cmd, true
	}
	next, cmd := t.showNewPromptPicker("")
	return next, cmd, true
}

func (t TUI) showNewPromptPicker(name string) (TUI, tea.Cmd) {
	options, values := listPromptTemplates()
	if len(options) == 0 {
		return t.runCreateSession(name, "")
	}

	displayOptions := append(options, "Custom")
	displayValues := append(values, "")

	t.popup = &Popup{
		kind:    popupSingleSelect,
		title:   "Session description",
		options: displayOptions,
		values:  displayValues,
		cursor:  0,
		onConfirm: func(chosen string) any {
			if chosen == "" {
				return SessionNewCustomSubmit{name: name}
			}
			return SessionNewPromptSubmit{name: name, body: readPromptTemplate(chosen)}
		},
	}
	return t, nil
}

func (t TUI) showNewCustomPopup(name string) (TUI, tea.Cmd) {
	return t.openInput("Session description", "", "", inputMultiline, func(t TUI, value string) (tea.Model, tea.Cmd) {
		return t.runCreateSession(name, value)
	})
}

func (t TUI) runCreateSession(name, body string) (TUI, tea.Cmd) {
	id, err := session.New("cli-")
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("create session failed: %v", err)) + "\n")
	}

	if name == "" {
		name = utils.ShortenSessionID(id)
	}
	if err := configbot.Save(id, name, body, true); err != nil {
		slog.Debug("sessionBot.Save", slog.String("session", id), slog.String("error", err.Error()))
	}

	previous := t.currentSessionID
	t.currentSessionID = id
	t.currentSessionName, _ = configbot.Get(id)

	t.tokens = 0
	t.lastIn = 0
	t.lastContext = 0
	t.lastOut = 0
	t.lastCacheRead = 0
	t.lastCacheCreate = 0
	t.currentModel = ""
	t.activity = ""

	t = t.restartTailer()

	label := utils.ShortenSessionID(id)
	if name != "" && name != label {
		label = fmt.Sprintf("%s (%s)", name, label)
	}
	slog.Debug("session created", slog.String("session", label), slog.String("previous", previous))

	return t, tea.Sequence(
		tea.ClearScreen,
		tea.Println(headerBlock(t.daemonStatus, t.httpStatus, t.discordStatus, t.telegramStatus, t.lineStatus, t.currentSessionID)),
	)
}

func listPromptTemplates() (options, values []string) {
	dir := filesystem.PromptsDir
	if !go_pkg_filesystem_reader.IsDir(dir) {
		return nil, nil
	}
	files, err := go_pkg_filesystem_reader.ListFiles(dir)
	if err != nil {
		return nil, nil
	}
	for _, f := range files {
		if !strings.HasSuffix(f.Name, ".md") {
			continue
		}
		options = append(options, strings.TrimSuffix(f.Name, ".md"))
		values = append(values, filepath.Join(dir, f.Name))
	}
	return options, values
}

func readPromptTemplate(path string) string {
	raw, err := go_pkg_filesystem.ReadText(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(raw)
}
