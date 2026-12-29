package tui

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"
	"github.com/pardnchiu/go-pkg/utils/msg"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	"github.com/pardnchiu/go-pkg/filesystem/keychain"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"

	agenttypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/runtime"
	"github.com/pardnchiu/agenvoy/internal/runtime/chatbot/discord"
	"github.com/pardnchiu/agenvoy/internal/runtime/chatbot/line"
	"github.com/pardnchiu/agenvoy/internal/runtime/chatbot/telegram"
	"github.com/pardnchiu/agenvoy/internal/runtime/install"
	"github.com/pardnchiu/agenvoy/internal/session/config"
	configbot "github.com/pardnchiu/agenvoy/internal/session/config/bot"
	"github.com/pardnchiu/agenvoy/internal/tools/interactive"
	"github.com/pardnchiu/agenvoy/internal/utils"
)

const (
	historyLoad = 100
)

const (
	agentModeSafe = iota
	agentModeAuto
	agentModeTrust
)

type TUI struct {
	extensions       map[string]install.State
	extensionPolling map[string]bool

	bashMode bool
	ctx      context.Context
	textarea textarea.Model
	spinner  spinner.Model

	running           bool
	emitted           bool
	backgroundRunning int
	cancelExec        context.CancelCauseFunc
	interruptAt       time.Time
	runStartedAt      time.Time
	lastInput         string
	connecting        bool

	popup         *Popup
	popupQueue    []Pending
	eventQueue    []agenttypes.Event
	execDone      *agentExecDone
	popupOrigin   *Popup
	botBodyDraft  string
	roleBodyDraft string
	mcpAdd        *mcpAddDraft
	mcpClient     *mcpClientDraft
	mcpOAuth      *oauthState
	modelAdd      *modelAddItem

	selector     *CmdSelector
	notice       string
	noticeOffset int

	currentModel       string
	quotaModel         string
	quotaText          string
	quotaLoading       bool
	currentSessionID   string
	currentSessionName string
	activity           string
	toolLog            []string
	lastIn             int
	lastOut            int
	lastCacheRead      int
	lastCacheCreate    int
	lastContext        int

	tailCancel context.CancelFunc

	tokens         int
	width          int
	height         int
	cwd            string
	webuiStatus    string
	discordStatus  string
	telegramStatus string
	lineStatus     string
	runTarget      string
	streaming      bool
	textTail       bool
	gap            bool
	tableBuf       []string

	toolBuf         []string
	toolCount       int
	subCount        int
	subActive       int
	subBuf          map[string]*subagentLive
	subOrder        []string
	todos           []agenttypes.TodoItem
	pendingSteer    []string
	inputHistory    []string
	inputHistoryIdx int

	quitting bool

	popupOnScreen bool

	renderedWidth int
	resizeGen     int

	agentMode int
}

func (t TUI) Init() tea.Cmd {
	sid := strings.TrimSpace(t.currentSessionID)
	seq := []tea.Cmd{tea.ClearScreen}
	if sid != "" {
		seq = append(seq, tea.Println(headerBlock(t.webuiStatus, t.discordStatus, t.telegramStatus, t.lineStatus, t.currentSessionID, t.width)))
	}
	seq = append(seq, func() tea.Msg { return initTailer{} })
	if sid != "" {
		if n := len(interactive.ListResumablePending(sid)); n > 0 {
			slog.Debug("tui: resumable pending tasks",
				slog.String("session", sid),
				slog.Int("count", n))
		}
	} else {
		seq = append(seq, func() tea.Msg { return StartupSelectSession{} })
	}
	return tea.Batch(tea.Sequence(seq...), t.spinner.Tick, pollBackground(), checkLatestRelease(t.ctx))
}

func checkLatestRelease(ctx context.Context) tea.Cmd {
	if runtime.IsDev() {
		return nil
	}
	return func() tea.Msg {
		latest, err := runtime.LatestRelease(ctx)
		if err != nil {
			slog.Debug(msg.Text(msg.Unavailable, "tui: checkLatestRelease"), slog.String("error", err.Error()))
			return nil
		}
		if latest == runtime.CurrentVersion {
			return nil
		}
		return noticeMsg{text: msgWarn(fmt.Sprintf("new release %s available (current %s)  run /update to upgrade", latest, runtime.CurrentVersion))}
	}
}

type BackgroundCancelPick struct {
	session   string
	legs      []interactive.RunningLeg
	confirmed bool
}

type BackgroundLogPick struct {
	session string
	leg     interactive.RunningLeg
}

type CancelRunConfirm struct {
	yes   bool
	pause bool
}

type StartupSelectSession struct{}

type StartupSessionSelect struct {
	id string
}

type StartupSessionSkip struct{}

func newModel(ctx context.Context) TUI {
	textArea := textarea.New()
	textArea.Placeholder = `/ commands  shift+u usage  shift+f fast  shift+g guide  shift+p workdir`
	textArea.CharLimit = 8000
	textArea.SetHeight(1)
	textArea.ShowLineNumbers = false
	textArea.FocusedStyle.CursorLine = lipgloss.NewStyle()
	textArea.Focus()
	textArea.Cursor.Style = whiteStyle
	textArea.Cursor.SetMode(cursor.CursorStatic)
	textArea.SetPromptFunc(2, func(lineIdx int) string {
		if lineIdx == 0 {
			return whiteStyle.Render("❯ ")
		}
		return "  "
	})

	sp := spinner.New()
	sp.Spinner = spinner.Spinner{
		Frames: []string{"⠾", "⠷", "⠯", "⠟", "⠻", "⠽"},
		FPS:    time.Second / 8,
	}
	sp.Style = lipgloss.NewStyle()

	cwd, err := os.Getwd()
	if err != nil {
		cwd = "?"
	} else if realPath, err := go_pkg_filesystem.RealPath(cwd); err == nil {
		cwd = realPath
	}

	refreshBotNames()

	currentSID := ""
	currentName := ""

	sessions := listSessions()
	if len(sessions) == 1 {
		currentSID = sessions[0].id
	}
	if currentSID != "" {
		currentName, _ = configbot.Get(currentSID)
	}

	agentMode := agentModeSafe
	if filesystem.WorkDirAllowsAll(cwd) {
		agentMode = agentModeAuto
	}

	width := defaultWrapWidth
	if w, _, err := term.GetSize(os.Stdout.Fd()); err == nil && w > 0 {
		width = w
	}

	return TUI{
		ctx:                ctx,
		textarea:           textArea,
		spinner:            sp,
		cwd:                cwd,
		agentMode:          agentMode,
		connecting:         true,
		webuiStatus:        getWebUIStatus(),
		discordStatus:      getDiscordStatus(),
		telegramStatus:     getTelegramStatus(),
		lineStatus:         getLineStatus(),
		width:              width,
		currentSessionID:   currentSID,
		currentSessionName: currentName,
		inputHistory:       loadInputHistory(currentSID),
		inputHistoryIdx:    -1,
	}
}

func getDiscordStatus() string {
	cfg, err := config.Load()
	if err != nil || cfg == nil || !cfg.DiscordEnabled || keychain.Get(discord.Key) == "" {
		return ""
	}
	name := cfg.DiscordUsername
	if name == "" {
		name = "enabled"
	}
	return textStyle.Render("discord: ") + okayStyle.Render(name)
}

func getTelegramStatus() string {
	cfg, err := config.Load()
	if err != nil || cfg == nil || !cfg.TelegramEnabled || keychain.Get(telegram.Key) == "" {
		return ""
	}
	name := cfg.TelegramUsername
	if name == "" {
		name = "enabled"
	}
	return textStyle.Render("telegram: ") + okayStyle.Render(name)
}

func getLineStatus() string {
	cfg, err := config.Load()
	if err != nil || cfg == nil || !cfg.LineEnabled || keychain.Get(line.SecretKey) == "" || keychain.Get(line.TokenKey) == "" {
		return ""
	}
	name := cfg.LineUsername
	if name == "" {
		name = "enabled"
	}
	return textStyle.Render("line: ") + okayStyle.Render(name)
}

func getWebUIStatus() string {
	r, err := runtime.Read()
	if err != nil || r == nil || !runtime.IsAlive(r.PID) {
		return textStyle.Render("webui: ") + errorStyle.Render("failed")
	}
	host := "localhost:" + filesystem.Port
	return textStyle.Render("webui: ") + ansi.SetHyperlink("http://"+host) + okayStyle.Render(host) + ansi.ResetHyperlink()
}

func refreshBotNames() {
	dirs, err := go_pkg_filesystem_reader.ListDirs(filesystem.SessionsDir)
	if err != nil {
		return
	}
	for _, d := range dirs {
		refreshBotName(d.Name)
	}
}

func refreshBotName(sid string) {
	chatID, _, channelID, _ := configbot.GetChannel(sid)

	var authPath, id string
	switch {
	case strings.HasPrefix(sid, "tg-"):
		authPath, id = filesystem.TelegramAuthPath, chatID
	case strings.HasPrefix(sid, "dc-"):
		authPath, id = filesystem.DiscordAuthPath, channelID
	case strings.HasPrefix(sid, "ln-"):
		authPath, id = filesystem.LineAuthPath, chatID
	default:
		return
	}
	if id == "" {
		return
	}

	if n := configbot.FormatName(utils.LookupChatName(authPath, id)); n != "" {
		configbot.ReplaceDefault(sid, n)
	}
}

func loadSessionTail(sid string, width int, cwd string, all bool) []tea.Cmd {
	if strings.TrimSpace(sid) == "" {
		return nil
	}
	lines := readAllLines(filesystem.ActionLogPath(sid), width, cwd)
	if len(lines) == 0 {
		return nil
	}
	label := "recent history"
	if all {
		label = "full history"
	} else if len(lines) > historyLoad {
		lines = lines[len(lines)-historyLoad:]
	}

	slog.Debug("tui: "+label+" loaded",
		slog.String("session", sid),
		slog.Int("lines", len(lines)))
	cmds := make([]tea.Cmd, 0, len(lines)*2+1)
	for i, l := range lines {
		cmds = append(cmds, tea.Println(l.line))
		if i+1 < len(lines) && (lines[i+1].kind == "done" || lines[i+1].kind == "canceled" || lines[i+1].kind == "tool_skipped") {
			continue
		}
		cmds = append(cmds, tea.Println(""))
	}
	return cmds
}
