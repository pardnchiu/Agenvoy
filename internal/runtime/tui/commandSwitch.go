package tui

import (
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	sessionmanager "github.com/pardnchiu/agenvoy/internal/session"
	configbot "github.com/pardnchiu/agenvoy/internal/session/config/bot"
	sessionlog "github.com/pardnchiu/agenvoy/internal/session/log"
	"github.com/pardnchiu/agenvoy/internal/utils"
)

type Session struct {
	id       string
	name     string
	activeAt time.Time
}

const (
	sessionBotPrefix = "bot:"
	sessionNameWidth = 24
)

func (t TUI) commandSessions(parts []string) (TUI, tea.Cmd, bool) {
	sid := strings.TrimSpace(t.currentSessionID)
	if len(parts) == 2 && slices.Contains([]string{"name", "id", "role"}, parts[1]) {
		if sid == "" {
			return t, notice(msgError("no current session") + "\n"), true
		}
		next, cmd := t.openBotField(sid, parts[1])
		return next, cmd, true
	}
	if len(parts) >= 2 {
		selfID := strings.Join(parts[1:], " ")
		id := sessionmanager.GetSessionIDBySelfID(selfID)
		if id == "" {
			return t, notice(msgError(fmt.Sprintf("no session with self id %q", selfID)) + "\n"), true
		}
		next, cmd := t.runCommandSwitch(id)
		return next, cmd, true
	}

	current := t.currentSessionID
	next, cmd := t.openLoading("/session", func() *Popup { return sessionPopup(current, sid) })
	return next, cmd, true
}

func sessionPopup(current, sid string) *Popup {
	popup := popupSwitch(current)
	if len(popup.options) == 0 {
		return messagePopup("/session", "no session yet  /new creates one")
	}
	popup.subtitle = "pick a session to switch to"
	if sid != "" {
		popup.subtitle = "pick a session to switch to  or edit the current session's name / self id / role below"
	}
	fillSessions := popup.onTab
	popup.onTab = func(p *Popup) tea.Cmd {
		fillSessions(p)
		if sid == "" {
			return nil
		}
		selfID, name, _ := configbot.GetPersona(sid)
		withValue := func(desc, value string) string {
			if value == "" {
				return hintStyle.Render(desc)
			}
			return hintStyle.Render(desc+" ") + okayStyle.Render("["+value+"]")
		}
		p.options = append(p.options, "")
		p.values = append(p.values, "")
		p.options = append(p.options, optionColumn([]string{"name", "self id", "role"}, []string{
			withValue("session display name", name),
			withValue("used to call this session by id", selfID),
			hintStyle.Render("system prompt for this session"),
		})...)
		p.values = append(p.values, sessionBotPrefix+"name", sessionBotPrefix+"id", sessionBotPrefix+"role")
		return nil
	}
	popup.onTab(popup)
	popup.onConfirm = func(chosen string) any {
		if field, ok := strings.CutPrefix(chosen, sessionBotPrefix); ok {
			return BotFieldPick{field: field}
		}
		return SessionSelect{id: chosen}
	}
	popup.onDelete = func(chosen string) any {
		if strings.HasPrefix(chosen, sessionBotPrefix) {
			return nil
		}
		return SessionDeletePick{id: chosen}
	}
	return popup
}

func (t TUI) runCommandSwitch(id string) (TUI, tea.Cmd) {
	if id == t.currentSessionID {
		return t, nil
	}
	previous := t.currentSessionID
	t.currentSessionID = id
	t.currentSessionName, _ = configbot.Get(id)
	t.inputHistory = loadInputHistory(id)
	t.inputHistoryIdx = -1
	t = t.restartTailer()

	t.tokens = 0
	t.lastIn = 0
	t.lastContext = 0
	t.lastOut = 0
	t.lastCacheRead = 0
	t.lastCacheCreate = 0
	t.currentModel = ""
	t.activity = ""

	slog.Debug("session switched", slog.String("to", id), slog.String("from", previous))

	return t, tea.Sequence(
		tea.ClearScreen,
		tea.Println(headerBlock(t.webuiStatus, t.discordStatus, t.telegramStatus, t.currentSessionID, t.width)),
	)
}

func listSessions() []Session {
	dirs, err := go_pkg_filesystem_reader.ListDirs(filesystem.SessionsDir)
	if err != nil {
		return nil
	}

	results := make([]Session, 0, len(dirs))
	for _, dir := range dirs {
		sid := dir.Name
		if strings.HasPrefix(sid, "temp-") || strings.HasPrefix(sid, ".") {
			continue
		}
		refreshBotName(sid)
		name, _ := configbot.Get(sid)
		results = append(results, Session{
			id:       sid,
			name:     name,
			activeAt: sessionlog.LastActiveAt(sid),
		})
	}
	sort.Slice(results, func(i, j int) bool {
		if cmp := results[j].activeAt.Compare(results[i].activeAt); cmp != 0 {
			return cmp < 0
		}
		if a, b := sessionRank(results[i].id), sessionRank(results[j].id); a != b {
			return a < b
		}
		return results[i].id < results[j].id
	})
	return results
}

func sessionRank(sessionID string) int {
	switch sessionPrefix(sessionID) {
	case "cli-":
		return 0
	case "tg-":
		return 1
	case "dc-":
		return 2
	case "chat-":
		return 4
	case "temp-":
		return 5
	default:
		return 3
	}
}

func sessionPrefix(sessionID string) string {
	head, _, ok := strings.Cut(sessionID, "-")
	if !ok {
		return sessionID
	}
	return head + "-"
}

func sessionTabs(sessions []Session) []string {
	seen := map[string]bool{}
	prefixes := make([]string, 0, len(sessions))
	for _, e := range sessions {
		prefix := sessionPrefix(e.id)
		if seen[prefix] {
			continue
		}
		seen[prefix] = true
		prefixes = append(prefixes, prefix)
	}
	sort.Slice(prefixes, func(i, j int) bool {
		if a, b := sessionRank(prefixes[i]), sessionRank(prefixes[j]); a != b {
			return a < b
		}
		return prefixes[i] < prefixes[j]
	})
	if len(prefixes) < 2 {
		return nil
	}
	return append([]string{"all"}, prefixes...)
}

func popupSwitch(sid string) *Popup {
	sessions := listSessions()

	sort.SliceStable(sessions, func(i, j int) bool {
		if sessions[i].id == sid && sessions[j].id != sid {
			return true
		}
		if sessions[j].id == sid && sessions[i].id != sid {
			return false
		}
		return false
	})

	popup := &Popup{
		kind:        popupSingleSelect,
		title:       "/session",
		maxVisible:  cmdSelectorMaxVisible,
		enterAction: "switch",
		tabs:        sessionTabs(sessions),
	}
	popup.onTab = func(p *Popup) tea.Cmd {
		fillSwitchOptions(p, sessions, sid)
		return nil
	}
	popup.onTab(popup)
	return popup
}

func sessionNameCell(e Session) string {
	name := strings.Join(strings.Fields(e.name), " ")
	if name == "" || e.name == e.id {
		name = "-"
	}
	name = ansi.Truncate(name, sessionNameWidth, "...")
	return name + strings.Repeat(" ", max(sessionNameWidth-ansi.StringWidth(name), 0))
}

func fillSwitchOptions(p *Popup, sessions []Session, sid string) {
	tab := ""
	if p.tabIdx > 0 && p.tabIdx < len(p.tabs) {
		tab = p.tabs[p.tabIdx]
	}

	list := make([]Session, 0, len(sessions))
	for _, e := range sessions {
		if tab == "" || strings.HasPrefix(e.id, tab) {
			list = append(list, e)
		}
	}

	names := make([]string, 0, len(list)+1)
	sids := make([]string, 0, len(list)+1)
	cursor := 0
	for i, e := range list {
		label := sessionNameCell(e) + "  " + utils.ShortenSessionID(e.id)
		if e.id == sid {
			label += " " + systemStyle.Render("[current]")
			cursor = i
		}
		names = append(names, label)
		sids = append(sids, e.id)
	}

	p.options = names
	p.values = sids
	p.cursor = cursor
}
