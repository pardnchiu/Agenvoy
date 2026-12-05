package tui

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pardnchiu/go-pkg/filesystem/keychain"

	"github.com/pardnchiu/agenvoy/internal/agents/audio"
	agentimage "github.com/pardnchiu/agenvoy/internal/agents/image"
	"github.com/pardnchiu/agenvoy/internal/session/config"
)

type KeySelect struct {
	key string
}

type KeyDeletePick struct {
	key string
}

type KeyDeleteConfirm struct {
	key string
	yes bool
}

func (t TUI) commandKey(parts []string) (TUI, tea.Cmd, bool) {
	if len(parts) > 1 {
		cfg, err := config.Load()
		if err != nil {
			return t, notice(msgError(fmt.Sprintf("session.Load: %v", err)) + "\n"), true
		}
		target := strings.TrimSpace(parts[1])
		if !slices.Contains(cfg.Keys, target) {
			return t, notice(msgError(fmt.Sprintf("key not recorded: %q", target)) + "\n"), true
		}
		next, cmd := t.openKeyValuePrompt(target)
		return next, cmd, true
	}

	next, cmd := t.openLoading("/key", keyPopup)
	return next, cmd, true
}

func keyPopup() *Popup {
	cfg, err := config.Load()
	if err != nil {
		return errorPopup("/key", fmt.Sprintf("session.Load: %v", err))
	}
	if len(cfg.Keys) == 0 {
		return messagePopup("/key", "no key recorded yet")
	}

	return &Popup{
		kind:        popupSingleSelect,
		title:       "/key",
		subtitle:    "update keychain value",
		options:     cfg.Keys,
		values:      cfg.Keys,
		enterAction: "edit",
		onConfirm: func(chosen string) any {
			return KeySelect{key: chosen}
		},
		onDelete: func(chosen string) any {
			return KeyDeletePick{key: chosen}
		},
	}
}

func (t TUI) openKeyDeleteConfirm(key string) (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:     popupSingleSelect,
		title:    "Delete " + key + " ?",
		subtitle: "removed from the OS keychain and from the recorded key list",
		options:  []string{"No", "Yes"},
		values:   []string{"no", "yes"},
		onConfirm: func(chosen string) any {
			return KeyDeleteConfirm{key: key, yes: chosen == "yes"}
		},
		onCancel: func() any {
			return KeyDeleteConfirm{key: key}
		},
	}
	return t, nil
}

func (t TUI) runKeyDelete(key string) (TUI, tea.Cmd) {
	if err := keychain.Delete(key); err != nil {
		return t, notice(msgError(fmt.Sprintf("keychain.Delete %s: %v", key, err)) + "\n")
	}
	if err := config.DeleteKey(key); err != nil {
		return t, notice(msgError(fmt.Sprintf("config.DeleteKey %s: %v", key, err)) + "\n")
	}
	agentimage.Prune(context.Background())
	audio.Prune(context.Background(), audio.STT)
	audio.Prune(context.Background(), audio.TTS)

	next, cmd, _ := t.commandKey(nil)
	slog.Debug("key deleted", slog.String("key", key))
	return next, cmd
}

func (t TUI) openKeyValuePrompt(key string) (TUI, tea.Cmd) {
	return t.openInput("/key "+key, "Enter new value  Enter to submit  Esc to cancel", "", inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		if value == "" {
			return t, notice(msgError(fmt.Sprintf("key %s: value is required", key)) + "\n")
		}
		if err := keychain.Set(key, value); err != nil {
			return t, notice(msgError(fmt.Sprintf("keychain.Set %s: %v", key, err)) + "\n")
		}
		slog.Debug("key updated", slog.String("key", key))
		return t, nil
	})
}
