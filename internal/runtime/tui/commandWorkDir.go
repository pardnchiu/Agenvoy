package tui

import (
	"fmt"
	"log/slog"

	tea "github.com/charmbracelet/bubbletea"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"
)

func (t TUI) commandWorkDir() TUI {
	t, _ = t.openInput("Work directory", "absolute, ~/ or relative to now "+t.cwd, t.cwd, inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		return t.runWorkDirSubmit(value)
	})
	return t
}

func (t TUI) runWorkDirSubmit(value string) (TUI, tea.Cmd) {
	if value == "" {
		return t, notice(msgWarn("work directory: empty path") + "\n")
	}
	abs := go_pkg_utils.AbsPath(t.cwd, value)
	if !go_pkg_filesystem_reader.IsDir(abs) {
		return t, notice(msgError(fmt.Sprintf("[Not found] work directory: %s", abs)) + "\n")
	}
	if realPath, err := go_pkg_filesystem.RealPath(abs); err == nil {
		abs = realPath
	}
	t.cwd = abs
	slog.Debug("work directory updated", slog.String("dir", abs))
	return t, nil
}
