package tui

import (
	"fmt"
	"log/slog"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
)

type McpRemovePick struct {
	server string
}

func (t TUI) openMcpRemoveConfirm(server string) (TUI, tea.Cmd) {
	return t.openConfirmRemove("Remove "+server+" ?", "the server is disconnected and its oauth credentials are cleared",
		func(t TUI) (TUI, tea.Cmd) { return t.runMcpRemove(server) },
		func(t TUI) (TUI, tea.Cmd) {
			next, cmd, _ := t.commandMcp(nil)
			return next, cmd
		})
}

func (t TUI) runMcpRemove(server string) (TUI, tea.Cmd) {
	cfg, err := mcp.Load()
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("mcp.Load: %v", err)) + "\n")
	}
	if _, ok := cfg.Servers[server]; !ok {
		return t, notice(msgError(fmt.Sprintf("mcp server %q not found", server)) + "\n")
	}
	delete(cfg.Servers, server)
	if err := mcp.Save(cfg); err != nil {
		return t, notice(msgError(fmt.Sprintf("mcp.Save: %v", err)) + "\n")
	}
	if _, err := ipcClient.Load().MCP("disconnect", server); err != nil {
		slog.Warn("mcp disconnect",
			slog.String("server", server),
			slog.String("error", err.Error()))
	}

	slog.Debug("mcp removed", slog.String("server", server))
	if err := mcp.ClearOAuth(server); err != nil {
		return t, notice(msgWarn(fmt.Sprintf("oauth credentials left in keychain: %v", err)) + "\n")
	}
	return t, nil
}
