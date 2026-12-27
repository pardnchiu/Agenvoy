package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type inputMode int

const (
	inputLine inputMode = iota
	inputSecret
	inputPassword
	inputMultiline
)

type inputSubmit struct {
	value  string
	submit func(TUI, string) (tea.Model, tea.Cmd)
}

func (t TUI) openInput(title, content, value string, mode inputMode, submit func(TUI, string) (tea.Model, tea.Cmd)) (TUI, tea.Cmd) {
	kind := popupText
	if mode == inputSecret || mode == inputPassword {
		kind = popupSecret
	}
	multiline := mode == inputMultiline
	t.popup = &Popup{
		kind:      kind,
		title:     title,
		subtitle:  content,
		multiline: multiline,
		input:     newPopupInput(value, multiline),
		onConfirm: func(value string) any {
			if mode == inputPassword {
				return inputSubmit{value: strings.TrimRight(value, "\r\n"), submit: submit}
			}
			return inputSubmit{value: strings.TrimSpace(value), submit: submit}
		},
	}
	return t, nil
}
