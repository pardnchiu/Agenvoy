package tui

import (
	"fmt"
	"runtime"
	"slices"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pardnchiu/agenvoy/internal/runtime/extension"
	"github.com/pardnchiu/agenvoy/internal/runtime/ghidra"
	"github.com/pardnchiu/agenvoy/internal/runtime/install"
	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
)

type extensionItem struct {
	name      string
	title     string
	supported func() bool
	enabled   func() bool
}

var extensions = []extensionItem{
	{extension.COMPUTER_USE, "Computer use", mcp.ComputerUseSupported, mcp.ComputerUseEnabled},
	{extension.GHIDRA, "App decompiler", ghidra.Supported, ghidra.Enabled},
}

type ExtensionLoaded struct {
	name  string
	state install.State
	err   error
	poll  bool

	needPassword bool
}

type ExtensionPick struct {
	name   string
	action string
}

func findExtension(name string) extensionItem {
	return extensions[slices.IndexFunc(extensions, func(one extensionItem) bool { return one.name == name })]
}

func extensionValue(state install.State, enabled bool) string {
	switch {
	case state.Busy:
		return warnStyle.Render("installing...  Enter to see progress")
	case state.Error != "":
		return errorStyle.Render("failed  Enter to see why")
	case enabled:
		return okayStyle.Render("enable")
	}
	return hintStyle.Render("disable")
}

func loadExtension(name, action string, poll bool) tea.Msg {
	result, err := ipcClient.Load().MCP(action, name)
	loaded := ExtensionLoaded{name: name, err: err, poll: poll}
	if err == nil && result.Extension != nil {
		loaded.state = *result.Extension
	}
	return loaded
}

func enableExtension(name, password string) tea.Cmd {
	return func() tea.Msg {
		result, err := ipcClient.Load().EnableExtension(name, password)
		loaded := ExtensionLoaded{name: name, err: err}
		if result != nil {
			loaded.needPassword = result.NeedPassword
			if result.Extension != nil {
				loaded.state = *result.Extension
			}
		}
		return loaded
	}
}

func requestExtension(name, action string) tea.Cmd {
	return func() tea.Msg { return loadExtension(name, action, false) }
}

func loadExtensions() tea.Cmd {
	var cmds []tea.Cmd
	for _, one := range extensions {
		if one.supported() {
			cmds = append(cmds, requestExtension(one.name, "extension"))
		}
	}
	return tea.Batch(cmds...)
}

func (t TUI) withExtension(name string, state install.State) TUI {
	next := map[string]install.State{name: state}
	for key, value := range t.extensions {
		if key != name {
			next[key] = value
		}
	}
	t.extensions = next
	return t
}

func (t TUI) withExtensionPolling(name string, polling bool) TUI {
	next := map[string]bool{name: polling}
	for key, value := range t.extensionPolling {
		if key != name {
			next[key] = value
		}
	}
	t.extensionPolling = next
	return t
}

func (t TUI) selectExtension(name string) (TUI, tea.Cmd) {
	one, state := findExtension(name), t.extensions[name]
	switch {
	case !one.supported():
		return t.openConfig(name), nil
	case state.Busy || state.Error != "":
		return t.openExtension(one), requestExtension(name, "extension")
	case one.enabled():
		return t.openConfig(name), requestExtension(name, "extension_disable")
	}
	return t.startExtension(one)
}

func (t TUI) runExtensionPick(pick ExtensionPick) (TUI, tea.Cmd) {
	if pick.action == "extension_disable" {
		return t.openConfig(pick.name), requestExtension(pick.name, pick.action)
	}
	return t.startExtension(findExtension(pick.name))
}

func (t TUI) startExtension(one extensionItem) (TUI, tea.Cmd) {
	t = t.withExtension(one.name, install.State{Supported: true, Busy: true})
	return t.openExtension(one), enableExtension(one.name, "")
}

func (t TUI) askExtensionPassword(msg ExtensionLoaded) (TUI, tea.Cmd) {
	one := findExtension(msg.name)
	t = t.withExtension(msg.name, install.State{Supported: true})
	if t.popup == nil || t.popup.title != one.title && t.popup.extension != one.name {
		return t, notice(msgWarn(one.title+": needs your system password to install Homebrew; enable it again in /config") + "\n")
	}
	content := "Homebrew is not installed. Enter your system password to install it."
	if msg.err != nil {
		content = msg.err.Error()
	}
	back := t.popup.back
	var p *Popup
	t, cmd := t.openInput("System password:", content, "", inputPassword, func(t TUI, value string) (tea.Model, tea.Cmd) {
		t.popup = p
		if value == "" {
			p.status = warnStyle.Render("password is required; Esc to go back")
			return t, nil
		}
		p.verifying = true
		p.status = hintStyle.Render(verifyingHint(runtime.GOOS))
		return t.withExtension(one.name, install.State{Supported: true, Busy: true}), enableExtension(one.name, value)
	})
	p = t.popup
	p.extension, p.back = one.name, back
	return t, cmd
}

func (t TUI) openExtension(one extensionItem) TUI {
	p := &Popup{
		kind:      popupSingleSelect,
		title:     one.title,
		onConfirm: func(chosen string) any { return ExtensionPick{name: one.name, action: chosen} },
	}
	p.showExtension(t.extensions[one.name])
	t.popup = p
	return t
}

func (p *Popup) showExtension(state install.State) {
	elapsed := fmt.Sprintf("%d:%02d", state.Elapsed/60, state.Elapsed%60)
	p.options, p.values, p.readOnly, p.cursor = nil, nil, true, 0
	p.styledLines = nil
	switch {
	case state.Busy:
		label := map[string]string{
			install.STEP_DOWNLOAD: "downloading...",
			install.STEP_INSTALL:  "installing...",
			install.STEP_CONNECT:  "connecting...",
		}[state.Step]
		if label == "" {
			label = "preparing..."
		}
		if state.Detail != "" {
			label += "  " + state.Detail
		}
		p.styledLines = append(p.styledLines, warnStyle.Render(label)+hintStyle.Render("  "+elapsed))
	case state.Error != "":
		p.styledLines = append(p.styledLines, errorStyle.Render("failed: "+state.Error))
		p.options, p.values, p.readOnly = []string{"Retry"}, []string{"extension_enable"}, false
		if state.Enabled {
			p.options, p.values = append(p.options, "Disable"), append(p.values, "extension_disable")
		}
	case state.Enabled:
		p.styledLines = append(p.styledLines, okayStyle.Render("enabled")+hintStyle.Render("  "+elapsed))
		if state.Grant != "" {
			p.styledLines = append(p.styledLines, warnStyle.Render(grantHint(state.Grant)))
		}
	default:
		p.styledLines = append(p.styledLines, hintStyle.Render("disabled"))
	}
	if len(state.Lines) > 0 {
		p.styledLines = append(p.styledLines, "")
	}
	for _, line := range state.Lines {
		p.styledLines = append(p.styledLines, hintStyle.Render(line))
	}
	if state.Busy {
		p.styledLines = append(p.styledLines, "", hintStyle.Render("you can close this; it keeps running in the background"))
	}
}

func grantHint(command string) string {
	return "run `" + command + "` and allow Accessibility and Screen Recording for CuaDriver"
}

func (t TUI) runExtensionLoaded(msg ExtensionLoaded) (TUI, tea.Cmd) {
	if msg.poll {
		t = t.withExtensionPolling(msg.name, false)
	}
	if msg.needPassword {
		return t.askExtensionPassword(msg)
	}
	before, state := t.extensions[msg.name], msg.state
	if msg.err != nil {
		state = install.State{Error: msg.err.Error()}
	}
	t = t.withExtension(msg.name, state)
	title := findExtension(msg.name).title

	if p := t.popup; p != nil && p.extension == msg.name && p.verifying && (state.Busy || state.Enabled || state.Error != "") {
		t = t.openExtension(findExtension(msg.name))
		t.popup.back = p.back
	}

	shown := false
	for p := t.popup; p != nil; p = p.back {
		switch p.title {
		case title:
			p.showExtension(state)
			shown = shown || p == t.popup
		case "/config":
			t.refreshConfigRows(p)
			shown = shown || p == t.popup
		}
	}

	if state.Busy {
		if t.extensionPolling[msg.name] {
			return t, nil
		}
		return t.withExtensionPolling(msg.name, true), tea.Tick(time.Second, func(time.Time) tea.Msg {
			return loadExtension(msg.name, "extension", true)
		})
	}
	if !before.Busy || shown {
		return t, nil
	}
	if state.Error != "" {
		return t, notice(msgError(title+": "+state.Error) + "\n")
	}
	text := title + " enabled"
	if state.Grant != "" {
		text += ": " + grantHint(state.Grant)
	}
	return t, notice(msgWarn(text) + "\n")
}

func (t TUI) refreshConfigRows(p *Popup) {
	fresh := t.openConfig("").popup
	update := func(options, values []string) []string {
		next := slices.Clone(options)
		for i, value := range values {
			if j := slices.Index(fresh.allValues, value); j >= 0 && i < len(next) {
				next[i] = fresh.allOptions[j]
			}
		}
		return next
	}
	p.options = update(p.options, p.values)
	p.allOptions = update(p.allOptions, p.allValues)
}

func verifyingHint(goos string) string {
	if goos == "linux" {
		return "verifying... touch the fingerprint reader if you have one"
	}
	return "verifying..."
}
