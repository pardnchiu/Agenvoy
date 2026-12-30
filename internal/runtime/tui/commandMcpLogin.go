package tui

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
)

type mcpClientDraft struct {
	server string
	id     string
	secret string
}

type McpOAuthInfo struct {
	url string
}

type McpOAuthDone struct {
	name string
	err  error
}

type McpOAuthPaste struct {
	server string
	url    string
}

func (t TUI) openMcpClientID(server string) (TUI, tea.Cmd) {
	t.mcpClient = &mcpClientDraft{server: server}
	return t.openInput(fmt.Sprintf("%s  OAuth client ID", server), "from the provider console; register "+mcp.DefaultRedirectURI+" as its redirect URI", "", inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		id := value
		if id == "" {
			t.mcpClient = nil
			return t, notice(msgError("client id required") + "\n")
		}
		t.mcpClient.id = id
		return t.openMcpClientSecret()
	})
}

func (t TUI) openMcpClientSecret() (TUI, tea.Cmd) {
	return t.openInput("OAuth client secret (blank if public client)", "Google desktop clients issue one; PKCE-only servers do not", "", inputSecret, func(t TUI, value string) (tea.Model, tea.Cmd) {
		t.mcpClient.secret = value
		return t.openMcpClientRedirect()
	})
}

func (t TUI) openMcpClientRedirect() (TUI, tea.Cmd) {
	return t.openInput("OAuth redirect URI (blank = "+mcp.DefaultRedirectURI+")", "must match the provider console exactly", "", inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		return t.runMcpClientSave(value)
	})
}

func (t TUI) runMcpClientSave(redirectURI string) (TUI, tea.Cmd) {
	draft := t.mcpClient
	t.mcpClient = nil
	if draft == nil {
		return t, notice(msgError("mcp client state lost") + "\n")
	}
	if err := mcp.ClearOAuth(draft.server); err != nil {
		return t, notice(msgError(fmt.Sprintf("mcp.ClearOAuth: %v", err)) + "\n")
	}
	if err := mcp.SaveOAuthClient(draft.server, draft.id, draft.secret, redirectURI); err != nil {
		return t, notice(msgError(fmt.Sprintf("mcp.SaveOAuthClient: %v", err)) + "\n")
	}
	return t.startMcpLogin(draft.server)
}

func (t TUI) startMcpLogin(name string) (TUI, tea.Cmd) {
	ctx, cancel := context.WithTimeout(t.ctx, configs.OAUTH_LOGIN_TIMEOUT)

	t.mcpOAuth = &oauthState{
		provider:  name,
		mcpServer: name,
		cancel:    cancel,
	}
	t.popup = &Popup{
		kind:     popupOAuth,
		title:    fmt.Sprintf("%s OAuth  discovering authorization server...", name),
		subtitle: "browser will open automatically once the URL is ready",
		oauth:    t.mcpOAuth,
	}

	go func() {
		err := mcp.Login(ctx, name, func(url string) {
			send(McpOAuthInfo{url: url})
		})
		cancel()
		send(McpOAuthDone{name: name, err: err})
	}()
	return t, nil
}

func (t TUI) openMcpOAuthPaste(state *oauthState) (tea.Model, tea.Cmd) {
	t.popup = &Popup{
		kind:     popupText,
		title:    fmt.Sprintf("%s OAuth  paste the redirect URL", state.mcpServer),
		subtitle: "for browsers that cannot reach this machine's loopback listener",
		input:    newPopupInput("", false),
		oauth:    state,
		onConfirm: func(value string) any {
			return McpOAuthPaste{server: state.mcpServer, url: strings.TrimSpace(value)}
		},
	}
	return t, nil
}

func (t TUI) runMcpOAuthPaste(msg McpOAuthPaste) (TUI, tea.Cmd) {
	state := t.mcpOAuth
	if state == nil {
		state = &oauthState{provider: msg.server, mcpServer: msg.server}
	}
	t.popup = &Popup{
		kind:     popupOAuth,
		title:    fmt.Sprintf("%s OAuth  waiting for authorization...", msg.server),
		subtitle: "",
		oauth:    state,
	}
	if err := mcp.SubmitCallback(msg.server, msg.url); err != nil {
		return t, notice(msgError(fmt.Sprintf("%s oauth paste: %v", msg.server, err)) + "\n")
	}
	return t, nil
}

func (t TUI) runMcpOAuthInfo(msg McpOAuthInfo) (TUI, tea.Cmd) {
	if t.popup == nil || t.popup.kind != popupOAuth || t.popup.oauth == nil {
		return t, nil
	}
	t.popup.oauth.url = msg.url
	t.popup.title = fmt.Sprintf("%s OAuth  open browser to authorize", t.popup.oauth.provider)
	t.popup.subtitle = ""
	if msg.url != "" {
		openBrowser(msg.url)
	}
	return t, nil
}

func (t TUI) runMcpOAuthDone(msg McpOAuthDone) (TUI, tea.Cmd) {
	page := t.popup.page()
	t.popup = nil
	t.mcpOAuth = nil
	switch {
	case msg.err == nil:
		slog.Debug("mcp oauth authorized", slog.String("server", msg.name))
		next, cmd := t.reconnectMcpServer(msg.name)
		if next.popup != nil {
			next.popup.linkBack(page)
		}
		return next, cmd
	case errors.Is(msg.err, context.Canceled):
		return t, nil
	case errors.Is(msg.err, context.DeadlineExceeded):
		return t, notice(msgWarn("oauth timed out") + "\n")
	}
	return t, notice(msgError(fmt.Sprintf("%s oauth: %v", msg.name, msg.err)) + "\n")
}
