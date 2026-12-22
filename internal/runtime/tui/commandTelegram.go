package tui

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	go_llm_router "github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-pkg/utils/msg"

	go_bot_telegram "github.com/pardnchiu/go-bot/core/telegram"
	"github.com/pardnchiu/go-pkg/filesystem/keychain"

	"github.com/pardnchiu/agenvoy/internal/runtime/chatbot/telegram"
	"github.com/pardnchiu/agenvoy/internal/session/config"
)

type TelegramAction struct {
	action string
}

type TelegramTokenSubmit struct {
	token string
}

type TelegramDone struct {
	action string
	err    error
}

func (t TUI) commandTelegram(parts []string) (TUI, tea.Cmd, bool) {
	if len(parts) > 1 {
		switch parts[1] {
		case "enable", "disable":
			action := parts[1]
			return t, func() tea.Msg { return TelegramAction{action: action} }, true
		}
	}

	return t.commandChannel([]string{"channel", "telegram"})
}

func (t TUI) openTelegramTokenPrompt() (TUI, tea.Cmd) {
	return t.openInput("Telegram Bot Token", "from @BotFather  Enter to submit  Esc to cancel", "", inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		slog.Debug("tui: telegram verifying token")
		return t, enableTelegram(value)
	})
}

func enableTelegram(token string) tea.Cmd {
	return func() tea.Msg {
		if token == "" {
			return TelegramDone{action: "enable", err: msg.New(msg.Invalid, "token", "is required")}
		}
		username, err := verifyTelegram(token)
		if err != nil {
			return TelegramDone{action: "enable", err: err}
		}
		if err := keychain.Set(telegram.Key, token); err != nil {
			return TelegramDone{action: "enable", err: msg.Wrap(msg.Internal, "keychain: Set", "", err)}
		}
		cfg, err := config.Load()
		if err != nil {
			return TelegramDone{action: "enable", err: msg.Trace("session/config: Load", "", err)}
		}
		cfg.TelegramEnabled = true
		cfg.TelegramUsername = username
		if err := config.Save(cfg); err != nil {
			return TelegramDone{action: "enable", err: msg.Trace("session/config: Save", "", err)}
		}
		return TelegramDone{action: "enable"}
	}
}

func disableTelegram() tea.Cmd {
	return func() tea.Msg {
		cfg, err := config.Load()
		if err != nil {
			return TelegramDone{action: "disable", err: msg.Trace("session/config: Load", "", err)}
		}
		if !cfg.TelegramEnabled && cfg.TelegramUsername == "" && keychain.Get(telegram.Key) == "" {
			return TelegramDone{action: "disable"}
		}
		if err := keychain.Delete(telegram.Key); err != nil {
			slog.Warn("keychain.Delete telegram token",
				slog.String("error", err.Error()))
		}
		cfg.TelegramEnabled = false
		cfg.TelegramUsername = ""
		if err := config.Save(cfg); err != nil {
			return TelegramDone{action: "disable", err: msg.Trace("session/config: Save", "", err)}
		}
		return TelegramDone{action: "disable"}
	}
}

func verifyTelegram(token string) (string, error) {
	client, err := go_bot_telegram.New(token,
		go_bot_telegram.WithHTTPClient(go_llm_router.WithUserAgent(&http.Client{Timeout: time.Minute})))
	if err != nil {
		return "", msg.Wrap(msg.Upstream, "go_bot_telegram: New", "", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := client.Start(ctx); err != nil {
		return "", msg.Wrap(msg.Upstream, "go_bot_telegram: Start", "", err)
	}
	username := client.Status().Username
	_ = client.Close()
	return username, nil
}
