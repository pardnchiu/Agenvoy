package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

type PopupLoaded struct {
	target *Popup
	popup  *Popup
}

func (t TUI) openLoading(title string, build func() *Popup) (TUI, tea.Cmd) {
	target := &Popup{
		kind:        popupSingleSelect,
		title:       title,
		styledLines: []string{hintStyle.Render("  loading...")},
		readOnly:    true,
		reload:      func(t TUI) (TUI, tea.Cmd) { return t.openLoading(title, build) },
	}
	t.popup = target
	return t, func() tea.Msg {
		return PopupLoaded{target: target, popup: build()}
	}
}

func (t TUI) runPopupLoaded(msg PopupLoaded) (TUI, tea.Cmd) {
	if t.popup != msg.target || msg.popup == nil {
		return t, nil
	}
	if msg.popup.back == nil {
		msg.popup.back = msg.target.back
	}
	msg.popup.reload = msg.target.reload
	msg.popup.returned = msg.target.returned
	if msg.target.status != "" {
		msg.popup.status = msg.target.status
	}
	t.popup = msg.popup
	if msg.target.from != nil {
		return t, msg.popup.restore(msg.target.from)
	}
	return t, nil
}

func messagePopup(title, text string) *Popup {
	return &Popup{
		kind:        popupSingleSelect,
		title:       title,
		styledLines: []string{hintStyle.Render("  " + text)},
		readOnly:    true,
	}
}

func errorPopup(title, text string) *Popup {
	return &Popup{
		kind:        popupSingleSelect,
		title:       title,
		styledLines: []string{errorStyle.Render("  " + text)},
		readOnly:    true,
	}
}
