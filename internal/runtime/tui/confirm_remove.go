package tui

import tea "github.com/charmbracelet/bubbletea"

type ConfirmRemove struct {
	yes  bool
	run  func(TUI) (TUI, tea.Cmd)
	back func(TUI) (TUI, tea.Cmd)
}

type confirmBack struct {
	back func(TUI) (TUI, tea.Cmd)
}

func (t TUI) openConfirmRemove(title, content string, run, back func(TUI) (TUI, tea.Cmd)) (TUI, tea.Cmd) {
	t.popup = &Popup{
		kind:     popupSingleSelect,
		title:    title,
		subtitle: content,
		options:  []string{"No", "Yes"},
		values:   []string{"no", "yes"},
		onConfirm: func(chosen string) any {
			return ConfirmRemove{yes: chosen == "yes", run: run, back: back}
		},
		onCancel: func() any {
			return ConfirmRemove{run: run, back: back}
		},
	}
	return t, nil
}

func (t TUI) runConfirmRemove(msg ConfirmRemove) (TUI, tea.Cmd) {
	if !msg.yes {
		return msg.back(t)
	}
	next, cmd := msg.run(t)
	if next.popup != nil {
		return next, cmd
	}
	return next, tea.Sequence(cmd, func() tea.Msg { return confirmBack{back: msg.back} })
}
