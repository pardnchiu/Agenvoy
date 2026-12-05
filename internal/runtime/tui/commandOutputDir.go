package tui

import (
	"fmt"
	"log/slog"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/session/config"
)

func (t TUI) commandOutputDir() (TUI, tea.Cmd, bool) {
	next, cmd := t.openInput("Output dir", "blank uses ~/Downloads, or ~/.config/agenvoy/download without it  now "+filesystem.OutputDir(), filesystem.ConfigOutputDir, inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		return t.runOutputDirSubmit(value)
	})
	return next, cmd, true
}

func (t TUI) runOutputDirSubmit(value string) (TUI, tea.Cmd) {
	resolved, err := filesystem.ResolveOutputDir(value)
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("output-dir: %v", err)) + "\n")
	}

	dic, err := config.Get()
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("output-dir: %v", err)) + "\n")
	}
	dic["output_dir"] = value
	if err := config.Write(dic); err != nil {
		return t, notice(msgError(fmt.Sprintf("output-dir: %v", err)) + "\n")
	}
	filesystem.ConfigOutputDir = value

	slog.Debug("output dir updated", slog.String("dir", resolved))
	return t.openConfig(configOutputDir), nil
}
