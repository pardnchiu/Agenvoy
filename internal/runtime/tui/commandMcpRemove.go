package tui

import (
	"fmt"
	"log/slog"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
)

func (t TUI) openMcpRemoveConfirm(server string) (TUI, tea.Cmd) {
	return t.openConfirmRemove("Disconnect "+server+" ?", "the server is disconnected and its oauth credentials are cleared",
		func(t TUI) (TUI, tea.Cmd) { return t.runMcpRemove(server) },
		func(t TUI) (TUI, tea.Cmd) {
			parts := []string{"/mcp"}
			if cfg, err := mcp.Load(); err == nil {
				if _, ok := cfg.Connectors[server]; ok {
					parts = append(parts, "connector")
				}
			}
			next, cmd, _ := t.commandMcp(parts)
			return next, cmd
		})
}

func (t TUI) runMcpRemove(server string) (TUI, tea.Cmd) {
	cfg, err := mcp.Load()
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("mcp.Load: %v", err)) + "\n")
	}
	_, isServer := cfg.Servers[server]
	_, isConnector := cfg.Connectors[server]
	if !isServer && !isConnector {
		return t, notice(msgError(fmt.Sprintf("mcp server %q not found", server)) + "\n")
	}
	delete(cfg.Servers, server)
	delete(cfg.Connectors, server)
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
