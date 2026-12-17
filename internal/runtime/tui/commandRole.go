package tui

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"sort"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pardnchiu/agenvoy/internal/runtime/daemon"
)

const roleTimeout = 10 * time.Second

type roleEntry struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type RolePick struct {
	name string
}

type RoleRemovePick struct {
	name string
}

type RoleLoaded struct {
	name    string
	content string
	err     error
}

type RoleSaved struct {
	name string
	err  error
}

func (t TUI) commandRole() (TUI, tea.Cmd, bool) {
	next, cmd := t.openLoading("/role", rolePopup)
	return next, cmd, true
}

func rolePopup() *Popup {
	ctx, cancel := context.WithTimeout(context.Background(), roleTimeout)
	defer cancel()

	out, err := daemon.Get[map[string][]roleEntry](ctx, "/v1/roles", nil)
	if err != nil {
		return errorPopup("/role", fmt.Sprintf("role list: %v", err))
	}
	names := make([]string, 0, len(out["roles"]))
	for _, one := range out["roles"] {
		if one.Name != "" {
			names = append(names, one.Name)
		}
	}
	sort.Strings(names)

	options := []string{"New"}
	values := []string{""}
	if len(names) > 0 {
		options = append(options, "")
		values = append(values, "")
	}

	return &Popup{
		kind:     popupSingleSelect,
		title:    "/role",
		subtitle: "pick one to edit",
		options:  append(options, names...),
		values:   append(values, names...),
		onConfirm: func(chosen string) any {
			return RolePick{name: chosen}
		},
		onDelete: func(chosen string) any {
			return RoleRemovePick{name: chosen}
		},
		canDelete: func(chosen string) bool { return chosen != "" },
	}
}

func (t TUI) openRoleRemoveConfirm(name string) (TUI, tea.Cmd) {
	return t.openConfirmRemove("Remove "+name+" ?", "the role file is deleted",
		func(t TUI) (TUI, tea.Cmd) {
			ctx, cancel := context.WithTimeout(context.Background(), roleTimeout)
			defer cancel()
			if _, err := daemon.Delete[map[string]any](ctx, "/v1/role", map[string]any{"name": name}); err != nil {
				return t, notice(msgError(fmt.Sprintf("role remove %s: %v", name, err)) + "\n")
			}
			return t, nil
		},
		func(t TUI) (TUI, tea.Cmd) {
			next, cmd, _ := t.commandRole()
			return next, cmd
		})
}

func (t TUI) runRolePick(msg RolePick) (TUI, tea.Cmd) {
	if msg.name == "" {
		t.roleBodyDraft = ""
		return t.showRoleTitlePopup("", "")
	}

	name := msg.name
	return t, popupNext(t.popupOrigin, func() any {
		ctx, cancel := context.WithTimeout(context.Background(), roleTimeout)
		defer cancel()

		out, err := daemon.Get[roleEntry](ctx, "/v1/role/"+url.PathEscape(name), nil)
		if err != nil {
			return RoleLoaded{name: name, err: err}
		}
		return RoleLoaded{name: out.Name, content: out.Content}
	})
}

func (t TUI) runRoleLoaded(msg RoleLoaded) (TUI, tea.Cmd) {
	if msg.err != nil {
		return t, notice(msgError(fmt.Sprintf("role read %s: %v", msg.name, msg.err)) + "\n")
	}

	t.roleBodyDraft = msg.content
	return t.showRoleTitlePopup(msg.name, msg.name)
}

func (t TUI) showRoleTitlePopup(origin, title string) (TUI, tea.Cmd) {
	return t.openInput("role title", "", title, inputLine, func(t TUI, value string) (tea.Model, tea.Cmd) {
		return t.runRoleTitleSubmit(origin, value)
	})
}

func (t TUI) runRoleTitleSubmit(origin, title string) (TUI, tea.Cmd) {
	if title == "" {
		t.roleBodyDraft = ""
		return t, notice(msgError("role title required") + "\n")
	}
	return t.showRoleBodyPopup(origin, title)
}

func (t TUI) showRoleBodyPopup(origin, title string) (TUI, tea.Cmd) {
	draft := t.roleBodyDraft
	t.roleBodyDraft = ""
	return t.openInput(fmt.Sprintf("role description (%s)", title), "", draft, inputMultiline, func(t TUI, value string) (tea.Model, tea.Cmd) {
		return t, t.roleSaveCmd(origin, title, value)
	})
}

func (t TUI) roleSaveCmd(origin, title, body string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), roleTimeout)
		defer cancel()

		var out roleEntry
		var err error
		if origin == "" {
			out, err = daemon.Post[roleEntry](ctx, "/v1/role", map[string]any{"name": title, "content": body})
		} else {
			body := map[string]any{"name": origin, "content": body}
			if title != origin {
				body["rename"] = title
			}
			out, err = daemon.Patch[roleEntry](ctx, "/v1/role", body)
		}
		if err != nil {
			return RoleSaved{name: title, err: err}
		}
		return RoleSaved{name: out.Name}
	}
}

func (t TUI) runRoleSaved(msg RoleSaved) (TUI, tea.Cmd) {
	if msg.err != nil {
		return t, notice(msgError(fmt.Sprintf("role save %s: %v", msg.name, msg.err)) + "\n")
	}
	slog.Debug("role saved", slog.String("name", msg.name))
	return t, nil
}
