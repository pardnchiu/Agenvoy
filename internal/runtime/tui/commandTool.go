package tui

import (
	"context"
	"fmt"
	"log/slog"
	"path/filepath"
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pardnchiu/agenvoy/configs"
	agentsexecallowtool "github.com/pardnchiu/agenvoy/internal/agents/exec/allow/tool"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	historystore "github.com/pardnchiu/agenvoy/internal/runtime/store"
	runtimetooladapter "github.com/pardnchiu/agenvoy/internal/runtime/toolAdapter"
)

type ToolRemovePick struct {
	name string
}

type ToolRemoveConfirm struct {
	name string
	yes  bool
}

func (t TUI) commandTool() (TUI, tea.Cmd, bool) {
	next, cmd := t.openLoading("/tool", toolPopup)
	return next, cmd, true
}

func toolPopup() *Popup {
	popup := &Popup{
		kind:        popupSingleSelect,
		title:       "/tool",
		spaceAction: "toggle",
		openLabel:   "open folder",
		onOpen: func(chosen string) string {
			translator := runtimetooladapter.New(configs.SCRIPT_TOOL_PREFIX)
			if err := translator.Scan(filesystem.ScriptToolsDir); err != nil {
				return ""
			}
			_, dir, ok := translator.Lookup(chosen)
			if !ok {
				return ""
			}
			return dir
		},
		onDelete: func(chosen string) any {
			return ToolRemovePick{name: chosen}
		},
	}
	popup.onSpace = func(p *Popup, chosen string) tea.Cmd {
		translator := runtimetooladapter.New(configs.SCRIPT_TOOL_PREFIX)
		if err := translator.Scan(filesystem.ScriptToolsDir); err != nil {
			slog.Warn("runtimetooladapter.Translator.Scan",
				slog.String("dir", filesystem.ScriptToolsDir),
				slog.String("error", err.Error()))
		}
		if slices.Contains(translator.AlwaysAllowNames(), chosen) {
			p.subtitle = warnStyle.Render(chosen + " sets always_allow in its tool.json; edit that file to change it")
			return nil
		}
		if _, err := agentsexecallowtool.Toggle(chosen, ""); err != nil {
			p.subtitle = errorStyle.Render(fmt.Sprintf("allow %s: %v", chosen, err))
			return nil
		}
		fillAllowTools(p)
		return nil
	}
	fillAllowTools(popup)
	return popup
}

func fillAllowTools(p *Popup) {
	translator := runtimetooladapter.New(configs.SCRIPT_TOOL_PREFIX)
	if err := translator.Scan(filesystem.ScriptToolsDir); err != nil {
		slog.Warn("runtimetooladapter.Translator.Scan",
			slog.String("dir", filesystem.ScriptToolsDir),
			slog.String("error", err.Error()))
	}
	fixed := translator.AlwaysAllowNames()
	allowed := agentsexecallowtool.Read()

	var names []string
	for _, tool := range translator.GetTools() {
		if fn, ok := tool["function"].(map[string]any); ok {
			if name, ok := fn["name"].(string); ok {
				names = append(names, name)
			}
		}
	}

	settings := make([]string, len(names))
	for i, name := range names {
		switch {
		case slices.Contains(fixed, name):
			settings[i] = okayStyle.Render("allow") + hintStyle.Render("  tool.json")
		case allowed[name]:
			settings[i] = okayStyle.Render("allow")
		default:
			settings[i] = hintStyle.Render("ask")
		}
	}
	p.subtitle = "allowed script tools run without asking  " + filesystem.AllowToolPath
	p.styledLines = nil
	if len(names) == 0 {
		p.styledLines = []string{hintStyle.Render("  no script tool installed yet")}
	}
	p.options = optionColumn(names, settings)
	p.values = names
	p.cursor = min(p.cursor, max(len(p.options)-1, 0))
}

func (t TUI) openToolRemoveConfirm(name string) (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:     popupSingleSelect,
		title:    "Remove " + name + " ?",
		subtitle: "its folder moves to " + filesystem.ScriptToolTrashDir,
		options:  []string{"No", "Yes"},
		values:   []string{"no", "yes"},
		onConfirm: func(chosen string) any {
			return ToolRemoveConfirm{name: name, yes: chosen == "yes"}
		},
		onCancel: func() any {
			return ToolRemoveConfirm{name: name}
		},
	}
	return t, nil
}

func (t TUI) runToolRemove(name string) (TUI, tea.Cmd) {
	translator := runtimetooladapter.New(configs.SCRIPT_TOOL_PREFIX)
	if err := translator.Scan(filesystem.ScriptToolsDir); err != nil {
		slog.Warn("runtimetooladapter.Translator.Scan",
			slog.String("dir", filesystem.ScriptToolsDir),
			slog.String("error", err.Error()))
	}
	_, dir, ok := translator.Lookup(name)
	if !ok {
		next, cmd, _ := t.commandTool()
		return next, cmd
	}
	trashPath, err := filesystem.TrashDir(dir, filesystem.ScriptToolTrashDir, filepath.Base(dir))
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("tool remove: %v", err)) + "\n")
	}
	if err := historystore.RecordDelete(context.Background(), dir, trashPath, historystore.Meta{SessionID: t.currentSessionID, Tool: "tool"}); err != nil {
		slog.Debug("historystore.RecordDelete",
			slog.String("path", dir),
			slog.String("error", err.Error()))
	}
	next, cmd, _ := t.commandTool()
	return next, cmd
}
