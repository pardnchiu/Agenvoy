package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	historystore "github.com/pardnchiu/agenvoy/internal/runtime/store"
	"github.com/pardnchiu/agenvoy/internal/session"
	configbot "github.com/pardnchiu/agenvoy/internal/session/config/bot"
)

type BotFieldPick struct {
	field string
}

type BotPromptSubmit struct {
	name   string
	selfID string
	body   string
}

type BotCustomSubmit struct {
	name   string
	selfID string
}

type BotSaved struct {
	name string
	err  error
}

func (t TUI) openBotField(sid, field string) (TUI, tea.Cmd) {
	selfID, name, body := configbot.GetPersona(sid)
	if field == "role" {
		t.botBodyDraft = body
		return t.showBotPromptPicker(name, selfID)
	}

	existing, subtitle := name, "session display name"
	if field == "id" {
		existing, subtitle = selfID, "self id  A-Z a-z 0-9 _ - only  used to call this session by name"
	}
	return t.openInput("/session "+field, subtitle, existing, inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		return t.runBotFieldSubmit(field, value)
	})
}

func (t TUI) runBotFieldSubmit(field, value string) (TUI, tea.Cmd) {
	sid := strings.TrimSpace(t.currentSessionID)
	if sid == "" {
		return t, notice(msgError("no current session") + "\n")
	}
	selfID, name, body := configbot.GetPersona(sid)
	switch field {
	case "name":
		if cmd, ok := t.botCheckConflict(sid, value); !ok {
			return t, cmd
		}
		name = value
	case "id":
		if cmd, ok := t.botCheckSelfID(sid, value); !ok {
			return t, cmd
		}
		selfID = value
	}
	return t, t.botSaveCmd(sid, selfID, name, body)
}

func (t TUI) botCheckConflict(sid, name string) (tea.Cmd, bool) {
	if name == "" {
		return notice(msgError("bot name required") + "\n"), false
	}
	return nil, true
}

func (t TUI) botCheckSelfID(sid, selfID string) (tea.Cmd, bool) {
	if err := historystore.ValidSelfID(selfID); err != nil {
		return notice(msgError(""+err.Error()) + "\n"), false
	}
	if owner := session.GetSessionIDBySelfID(selfID); owner != "" && owner != sid {
		return notice(msgError(fmt.Sprintf("self id %q already used by session %s", selfID, owner)) + "\n"), false
	}
	return nil, true
}

func (t TUI) showBotPromptPicker(name, selfID string) (TUI, tea.Cmd) {
	options, values := listPromptTemplates()
	if len(options) == 0 {
		return t.showBotCustomPopup(name, selfID)
	}

	displayOptions := append(options, "Custom")
	displayValues := append(values, "")

	t.popup = &Popup{
		kind:    popupSingleSelect,
		title:   "/session role",
		options: displayOptions,
		values:  displayValues,
		cursor:  0,
		onConfirm: func(chosen string) any {
			if chosen == "" {
				return BotCustomSubmit{name: name, selfID: selfID}
			}
			return BotPromptSubmit{name: name, selfID: selfID, body: readPromptTemplate(chosen)}
		},
	}
	return t, nil
}

func (t TUI) showBotCustomPopup(name, selfID string) (TUI, tea.Cmd) {
	draft := t.botBodyDraft
	t.botBodyDraft = ""
	return t.openInput("/session role", "", draft, inputMultiline, func(t TUI, value string) (tea.Model, tea.Cmd) {
		sid := strings.TrimSpace(t.currentSessionID)
		if sid == "" {
			return t, notice(msgError("no current session") + "\n")
		}
		return t, t.botSaveCmd(sid, selfID, name, value)
	})
}

func (t TUI) botSaveCmd(sid, selfID, name, body string) tea.Cmd {
	err := configbot.SavePersona(sid, selfID, name, body)
	return func() tea.Msg { return BotSaved{name: name, err: err} }
}
