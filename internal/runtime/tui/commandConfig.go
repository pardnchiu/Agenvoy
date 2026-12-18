package tui

import (
	"context"
	"fmt"
	"log/slog"
	goruntime "runtime"
	"slices"
	"sync/atomic"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/runtime/mcp"
	"github.com/pardnchiu/agenvoy/internal/session/config"
	"github.com/pardnchiu/agenvoy/internal/startup"
)

const (
	configStartup   = "startup"
	configReplyLang = "reply_lang"
	configOutputDir = "output_dir"
	configAdminChat = "admin_chat"
	configOfficial  = "official_guide"
	configCmdNet    = "command_network"
	configHookNet   = "hook_network"
	configLAN       = "lan_access"
	configComputer  = "computer_use"
)

type ConfigSelect struct {
	key string
}

type ComputerUseDone struct {
	enable bool
	err    error
}

var computerUseBusy atomic.Bool

type StartupDone struct {
	action string
	detail string
	err    error
}

func (t TUI) commandConfig() (TUI, tea.Cmd, bool) {
	return t.openConfig(""), nil, true
}

func (t TUI) openConfig(focus string) TUI {
	startupValue := hintStyle.Render("disable")
	if startup.State() {
		startupValue = okayStyle.Render("enable")
	}
	officialValue := hintStyle.Render("disable")
	cmdNetValue := okayStyle.Render("enable")
	hookNetValue := okayStyle.Render("enable")
	lanValue := hintStyle.Render("disable")
	if cfg, err := config.Load(); err == nil {
		if cfg.OfficialGuideOn {
			officialValue = okayStyle.Render("enable")
		}
		if cfg.CommandNetOff {
			cmdNetValue = hintStyle.Render("disable")
		}
		if cfg.HookNetOff {
			hookNetValue = hintStyle.Render("disable")
		}
		if cfg.LANAccess {
			lanValue = warnStyle.Render("enable  do not leave it on")
		}
	}

	names := []string{"Startup on login", "Reply / WebUI language", "Output dir", "Admin Channel", "Official guide", "Command network", "Hook network", "LAN access"}
	settings := []string{
		startupValue,
		whiteStyle.Render(filesystem.CanonicalReplyLang(filesystem.GetReplyLang())),
		whiteStyle.Render(filesystem.OutputDir()),
		adminChatValue(),
		officialValue,
		cmdNetValue,
		hookNetValue,
		lanValue,
	}
	values := []string{configStartup, configReplyLang, configOutputDir, configAdminChat, configOfficial, configCmdNet, configHookNet, configLAN}
	if !configs.LAN_ENABLED {
		names, settings, values = names[:len(names)-1], settings[:len(settings)-1], values[:len(values)-1]
	}
	if mcp.ComputerUseSupported() {
		computerValue := hintStyle.Render("disable")
		enabled := mcp.ComputerUseEnabled()
		switch {
		case computerUseBusy.Load() && enabled:
			computerValue = warnStyle.Render("disabling...")
		case computerUseBusy.Load():
			computerValue = warnStyle.Render("installing...")
		case enabled:
			computerValue = okayStyle.Render("enable")
		}
		names = append(names, "Computer use")
		settings = append(settings, computerValue)
		values = append(values, configComputer)
	}
	options := optionColumn(names, settings)

	input := newPopupInput("", false)
	input.Placeholder = "Search settings..."
	input.SetPromptFunc(2, func(int) string {
		return hintStyle.Render("/ ")
	})

	t.popup = &Popup{
		kind:        popupSingleSelect,
		title:       "/config",
		options:     options,
		values:      values,
		allOptions:  options,
		allValues:   values,
		searchable:  true,
		input:       input,
		cursor:      max(slices.Index(values, focus), 0),
		enterAction: "change",
		reload:      func(t TUI) (TUI, tea.Cmd) { return t.openConfig(focus), nil },
		onConfirm: func(chosen string) any {
			return ConfigSelect{key: chosen}
		},
	}
	return t
}

func (t TUI) runConfigSelect(key string) (TUI, tea.Cmd) {
	switch key {
	case configStartup:
		if startup.State() {
			return t, setStartup("disable")
		}
		return t, setStartup("enable")

	case configReplyLang:
		next, cmd, _ := t.commandReplyLanguage()
		return next, cmd

	case configOutputDir:
		next, cmd, _ := t.commandOutputDir()
		return next, cmd

	case configAdminChat:
		next, cmd, _ := t.commandAdminChannel(nil)
		return next, cmd

	case configOfficial:
		return t.toggleOfficialGuide()

	case configCmdNet:
		return t.toggleCommandNetwork()

	case configHookNet:
		return t.toggleHookNetwork()

	case configLAN:
		if !configs.LAN_ENABLED {
			return t, nil
		}
		return t.openLANAccess()

	case configComputer:
		return t.toggleComputerUse()
	}
	return t, nil
}

func setStartup(action string) tea.Cmd {
	return func() tea.Msg {
		var (
			detail string
			err    error
		)
		if action == "enable" {
			detail, err = startup.Enable()
		} else {
			detail, err = startup.Disable()
		}
		return StartupDone{action: action, detail: detail, err: err}
	}
}

func (t TUI) toggleOfficialGuide() (TUI, tea.Cmd) {
	cfg, err := config.Load()
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("official-guide: %v", err)) + "\n")
	}
	dic, err := config.Get()
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("official-guide: %v", err)) + "\n")
	}
	dic["official_guide_enabled"] = !cfg.OfficialGuideOn
	if err := config.Write(dic); err != nil {
		return t, notice(msgError(fmt.Sprintf("official-guide: %v", err)) + "\n")
	}
	return t.openConfig(configOfficial), nil
}

func (t TUI) toggleCommandNetwork() (TUI, tea.Cmd) {
	cfg, err := config.Load()
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("command-network: %v", err)) + "\n")
	}
	dic, err := config.Get()
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("command-network: %v", err)) + "\n")
	}
	dic["command_network_disabled"] = !cfg.CommandNetOff
	if err := config.Write(dic); err != nil {
		return t, notice(msgError(fmt.Sprintf("command-network: %v", err)) + "\n")
	}
	return t.openConfig(configCmdNet), nil
}

func (t TUI) toggleHookNetwork() (TUI, tea.Cmd) {
	cfg, err := config.Load()
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("hook-network: %v", err)) + "\n")
	}
	dic, err := config.Get()
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("hook-network: %v", err)) + "\n")
	}
	dic["hook_network_disabled"] = !cfg.HookNetOff
	if err := config.Write(dic); err != nil {
		return t, notice(msgError(fmt.Sprintf("hook-network: %v", err)) + "\n")
	}
	return t.openConfig(configHookNet), nil
}

type ConfigLANChoice struct {
	choice string
}

func (t TUI) openLANAccess() (TUI, tea.Cmd) {
	cfg, err := config.Load()
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("lan-access: %v", err)) + "\n")
	}
	if cfg.LANAccess {
		return t.setLANAccess(false)
	}
	t.popup = &Popup{
		kind:     popupSingleSelect,
		title:    "LAN access lets any device on your network use the API without a password",
		subtitle: "for short use only  do not leave it on  turn it off when done",
		options:  []string{"Cancel", "Enable"},
		values:   []string{"cancel", "enable"},
		onConfirm: func(chosen string) any {
			return ConfigLANChoice{choice: chosen}
		},
	}
	return t, nil
}

func (t TUI) runLANChoice(choice string) (TUI, tea.Cmd) {
	if choice == "enable" {
		return t.setLANAccess(true)
	}
	return t.openConfig(configLAN), nil
}

func (t TUI) setLANAccess(enable bool) (TUI, tea.Cmd) {
	dic, err := config.Get()
	if err != nil {
		return t, notice(msgError(fmt.Sprintf("lan-access: %v", err)) + "\n")
	}
	dic["lan_access_enabled"] = enable
	if err := config.Write(dic); err != nil {
		return t, notice(msgError(fmt.Sprintf("lan-access: %v", err)) + "\n")
	}
	if enable {
		return t.openConfig(configLAN), notice(msgWarn("LAN access enabled: any device on your network can use the API without a password; turn it off when done") + "\n")
	}
	return t.openConfig(configLAN), nil
}

func (t TUI) toggleComputerUse() (TUI, tea.Cmd) {
	if !mcp.ComputerUseSupported() || !computerUseBusy.CompareAndSwap(false, true) {
		return t.openConfig(configComputer), nil
	}
	enable := !mcp.ComputerUseEnabled()
	ctx := t.ctx
	return t.openConfig(configComputer), func() tea.Msg {
		defer computerUseBusy.Store(false)
		if !enable {
			return ComputerUseDone{enable: false, err: mcp.DisableComputerUse()}
		}
		installCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
		defer cancel()
		return ComputerUseDone{enable: true, err: mcp.EnableComputerUse(installCtx)}
	}
}

func (t TUI) runComputerUseDone(msg ComputerUseDone) (TUI, tea.Cmd) {
	text := ""
	switch {
	case msg.err != nil:
		text = msgError(fmt.Sprintf("computer use: %v", msg.err))
	case !msg.enable:
		if _, err := ipcClient.Load().MCP("disconnect", mcp.COMPUTER_USE_SERVER); err != nil {
			slog.Warn("computer use disconnect", slog.String("error", err.Error()))
		}
	default:
		if _, err := ipcClient.Load().MCP("reconnect", mcp.COMPUTER_USE_SERVER); err != nil {
			text = msgError(fmt.Sprintf("computer use: %v", err))
		} else if goruntime.GOOS == "darwin" {
			text = msgWarn("computer use enabled: run `cua-driver permissions grant` and allow Accessibility and Screen Recording for CuaDriver")
		}
	}
	if t.popup != nil && t.popup.title == "/config" {
		t = t.openConfig(configComputer)
		t.popup.status = text
		return t, nil
	}
	if text == "" {
		return t, nil
	}
	return t, notice(text + "\n")
}
