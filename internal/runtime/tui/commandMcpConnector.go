package tui

import (
	"fmt"
	"slices"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
)

type McpConnectorPick struct {
	name string
}

func (t TUI) runMcpConnectorPick(name string) (TUI, tea.Cmd) {
	list := mcp.Connectors()
	i := slices.IndexFunc(list, func(c mcp.Connector) bool { return c.Name == name })
	if i < 0 {
		return t, notice(msgError(fmt.Sprintf("[Not found] connector: %q", name)) + "\n")
	}
	c := list[i]

	if c.ClientID == "" || c.ClientSecret != "" {
		return t.saveMcpConnector(c, c.ClientSecret)
	}
	return t.openInput(fmt.Sprintf("%s OAuth client secret", c.Label), "this build has no built-in secret; use the secret of OAuth app "+c.ClientID, "", inputSecret, func(t TUI, value string) (tea.Model, tea.Cmd) {
		if value == "" {
			return t, notice(msgError("[Invalid] client secret: required") + "\n")
		}
		return t.saveMcpConnector(c, value)
	})
}

func (t TUI) saveMcpConnector(c mcp.Connector, clientSecret string) (TUI, tea.Cmd) {
	if err := mcp.AddConnector(c, clientSecret); err != nil {
		return t, notice(msgError(fmt.Sprintf("mcp connector: %v", err)) + "\n")
	}
	return t.startMcpLogin(c.Name)
}
