package tui

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
)

const mcpReconnect = "reconnect"

type McpMenuPick struct {
	value string
}

type McpServerAction struct {
	server string
	action string
}

type McpReconnectDone struct {
	server string
	err    error
	info   mcp.ServerInfo
	menu   *Popup
	list   *Popup
}

func (t TUI) commandMcp(parts []string) (TUI, tea.Cmd, bool) {
	tab := 1
	if len(parts) > 1 {
		switch parts[1] {
		case "add":
			return t.commandMcpAdd()
		case "connector":
			tab = 0
		default:
			if _, ok := mcpServerStatus(parts[1]); ok {
				next, cmd := t.openMcpServerMenu(parts[1])
				return next, cmd, true
			}
		}
	}

	next, cmd := t.openLoading("/mcp", func() *Popup { return mcpPopup(tab) })
	return next, cmd, true
}

func mcpPopup(tab int) *Popup {
	servers := mcpStatusList()
	connectors := mcp.Connectors()
	cfg, _ := mcp.Load()

	input := newPopupInput("", false)
	input.Placeholder = "Search connectors..."
	input.SetPromptFunc(2, func(int) string {
		return hintStyle.Render("/ ")
	})

	popup := &Popup{
		kind:       popupSingleSelect,
		title:      "/mcp",
		tabs:       []string{"connector", "mcp"},
		maxVisible: cmdSelectorMaxVisible,
		input:      input,
		onConfirm: func(chosen string) any {
			if name, ok := strings.CutPrefix(chosen, "connector:"); ok {
				return McpConnectorPick{name: name}
			}
			if name, ok := strings.CutPrefix(chosen, "added:"); ok {
				return McpMenuPick{value: "server:" + name}
			}
			return McpMenuPick{value: chosen}
		},
	}
	statuses := map[string]mcp.ServerInfo{}
	plain := make([]mcp.ServerInfo, 0, len(servers))
	for _, s := range servers {
		statuses[s.Name] = s
		if !s.Connector {
			plain = append(plain, s)
		}
	}

	popup.onTab = func(p *Popup) tea.Cmd {
		p.cursor = 0
		p.input.Reset()
		p.searchable = p.tabIdx == 0
		p.allOptions, p.allValues, p.allTails = nil, nil, nil
		if p.tabIdx == 0 {
			fillMcpConnectorTab(p, connectors, cfg, statuses)
			p.allOptions, p.allValues, p.allTails = p.options, p.values, p.optionTail
		} else {
			fillMcpServerTab(p, plain)
		}
		return nil
	}
	popup.tabIdx = tab
	popup.onTab(popup)
	return popup
}

func fillMcpServerTab(p *Popup, list []mcp.ServerInfo) {
	options := make([]string, 0, len(list)+2)
	values := make([]string, 0, len(list)+2)
	tails := make([]string, 0, len(list)+2)

	maxName, maxTransport := 0, 0
	for _, s := range list {
		maxName = max(maxName, lipgloss.Width(s.Name))
		maxTransport = max(maxTransport, lipgloss.Width(s.Transport))
	}
	for _, s := range list {
		options = append(options, padToWidth(s.Name, maxName+2)+padToWidth(s.Transport, maxTransport+1))
		values = append(values, "server:"+s.Name)
		tails = append(tails, mcpStateLabel(s))
	}
	if len(list) > 0 {
		options = append(options, "")
		values = append(values, "")
		tails = append(tails, "")
	}
	p.options = append(options, "add")
	p.values = append(values, "add")
	p.optionTail = append(tails, "")
}

func fillMcpConnectorTab(p *Popup, list []mcp.Connector, cfg mcp.Config, statuses map[string]mcp.ServerInfo) {
	maxLabel := 0
	for _, c := range list {
		maxLabel = max(maxLabel, lipgloss.Width(c.Label))
	}

	var addedOptions, addedValues, addedTails, restOptions, restValues []string
	for _, c := range list {
		option := padToWidth(c.Label, maxLabel+2) + c.Description
		if _, ok := cfg.Connectors[c.Name]; !ok {
			restOptions = append(restOptions, option)
			restValues = append(restValues, "connector:"+c.Name)
			continue
		}
		tail := "[added]"
		if status, ok := statuses[c.Name]; ok {
			tail = mcpStateLabel(status)
		}
		addedOptions = append(addedOptions, option)
		addedValues = append(addedValues, "added:"+c.Name)
		addedTails = append(addedTails, tail)
	}

	p.options, p.values, p.optionTail = addedOptions, addedValues, addedTails
	if len(addedOptions) > 0 && len(restOptions) > 0 {
		p.options = append(p.options, "")
		p.values = append(p.values, "")
		p.optionTail = append(p.optionTail, "")
	}
	p.options = append(p.options, restOptions...)
	p.values = append(p.values, restValues...)
	p.optionTail = append(p.optionTail, make([]string, len(restOptions))...)
}

func mcpStatusList() []mcp.ServerInfo {
	result, err := ipcClient.Load().MCP("status", "")
	if err != nil {
		return nil
	}
	return result.Servers
}

func mcpServerStatus(name string) (mcp.ServerInfo, bool) {
	for _, s := range mcpStatusList() {
		if s.Name == name {
			return s, true
		}
	}
	return mcp.ServerInfo{}, false
}

func mcpStateLabel(s mcp.ServerInfo) string {
	switch {
	case !s.Connected:
		return errorStyle.Render("[disconnected]")
	case s.Error != "":
		return warnStyle.Render("[tools unavailable]")
	default:
		return okayStyle.Render("[connected]")
	}
}

func mcpServerSubtitle(info mcp.ServerInfo) string {
	subtitle := fmt.Sprintf("%s  %s", info.Transport, mcpStateLabel(info))
	if info.Error != "" {
		subtitle = fmt.Sprintf("%s\n%s", subtitle, errorStyle.Render(info.Error))
	}
	return subtitle
}

func (t TUI) openMcpServerMenu(name string) (TUI, tea.Cmd) {
	info, ok := mcpServerStatus(name)
	if !ok {
		return t, notice(msgError(fmt.Sprintf("mcp server %q not found", name)) + "\n")
	}

	values := []string{"tools", "", mcpReconnect}
	details := []string{"pick always-allowed tools", "", ""}

	cfg, err := mcp.Load()
	if err == nil && cfg.All()[name].IsOAuth() {
		login, detail := "login", "browser oauth"
		if mcp.HasOAuth(name) {
			login, detail = "relogin", "browser oauth  a token is already stored"
		}
		values = append([]string{login, "client"}, values...)
		details = append([]string{detail, "set oauth client id / secret"}, details...)
	}
	disconnectDetail := "stop connecting  removes the server from mcp.json and its oauth credentials"
	if info.Connector {
		disconnectDetail = "stop connecting  removes the connector and its oauth credentials"
	}
	values = append(values, "disconnect")
	details = append(details, disconnectDetail)
	options := optionColumn(values, details)

	t.popup = &Popup{
		kind:     popupSingleSelect,
		title:    "/mcp " + name,
		subtitle: mcpServerSubtitle(info),
		options:  options,
		values:   values,
		inPlace:  mcpReconnect,
		onEnter:  func(p *Popup, _ string) tea.Cmd { return startMcpReconnect(p, name) },
		reload:   func(t TUI) (TUI, tea.Cmd) { return t.openMcpServerMenu(name) },
		onConfirm: func(chosen string) any {
			return McpServerAction{server: name, action: chosen}
		},
	}
	return t, nil
}

func (t TUI) runMcpMenuPick(value string) (TUI, tea.Cmd) {
	if value == "add" {
		next, cmd, _ := t.commandMcpAdd()
		return next, cmd
	}
	if name, ok := strings.CutPrefix(value, "server:"); ok {
		return t.openMcpServerMenu(name)
	}
	return t, nil
}

func (t TUI) runMcpServerAction(msg McpServerAction) (TUI, tea.Cmd) {
	switch msg.action {
	case "login", "relogin":
		return t.startMcpLogin(msg.server)
	case "client":
		return t.openMcpClientID(msg.server)
	case "tools":
		return t.openMcpPermission(msg.server)
	case "disconnect":
		return t.openMcpRemoveConfirm(msg.server)
	}
	return t, nil
}

func (t TUI) reconnectMcpServer(name string) (TUI, tea.Cmd) {
	next, cmd := t.openMcpServerMenu(name)
	if next.popup == nil {
		return next, cmd
	}
	next.popup.cursor = max(slices.Index(next.popup.values, mcpReconnect), 0)
	return next, startMcpReconnect(next.popup, name)
}

func startMcpReconnect(p *Popup, name string) tea.Cmd {
	i := slices.Index(p.values, mcpReconnect)
	if i < 0 || p.loading != "" {
		return nil
	}
	p.loading = mcpReconnect
	p.options[i] = "connecting"

	return tea.Batch(
		func() tea.Msg { return spinner.TickMsg{} },
		func() tea.Msg {
			_, err := ipcClient.Load().MCP("reconnect", name)
			info, _ := mcpServerStatus(name)
			return McpReconnectDone{server: name, err: err, info: info, menu: p, list: mcpPopup(1)}
		},
	)
}

func (t TUI) runMcpReconnectDone(msg McpReconnectDone) (TUI, tea.Cmd) {
	p := msg.menu
	p.loading = ""
	label := "connected"
	if msg.err != nil {
		label = mcpReconnect
		if msg.info.Error == "" {
			msg.info.Error = msg.err.Error()
		}
	}
	p.options[slices.Index(p.values, mcpReconnect)] = label
	p.subtitle = mcpServerSubtitle(msg.info)

	var cmd tea.Cmd
	if back := p.back; back != nil && back.title == msg.list.title {
		cmd = msg.list.restore(back)
		msg.list.reload, msg.list.back = back.reload, back.back
		p.back = msg.list
	}
	if msg.err != nil && t.popup != p {
		return t, tea.Batch(cmd, notice(msgError(fmt.Sprintf("%s reconnect: %v", msg.server, msg.err))+"\n"))
	}
	slog.Debug("mcp reconnect done", slog.String("server", msg.server), slog.Bool("connected", msg.err == nil))
	return t, cmd
}
