package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	agentsexecallowskill "github.com/pardnchiu/agenvoy/internal/agents/exec/allow/skill"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
)

func (t TUI) commandScheduleMenu(_ []string) (TUI, tea.Cmd, bool) {
	next, cmd := t.openLoading("/schedule", t.schedulePopup)
	return next, cmd, true
}

func (t TUI) schedulePopup() *Popup {
	labels, tails, values := t.scheduleOptions()
	if len(labels) == 0 {
		return messagePopup("/schedule", "nothing scheduled yet  ask the agent to add one")
	}

	popup := &Popup{
		kind:       popupSingleSelect,
		title:      "/schedule",
		tabs:       []string{"schedule", "permission"},
		maxVisible: cmdSelectorMaxVisible,
	}
	popup.onTab = func(p *Popup) tea.Cmd {
		p.cursor = 0
		if p.tabIdx == 1 {
			p.enterAction = "change"
			p.optionTail = nil
			p.onConfirm, p.onDelete = nil, nil
			p.onEnter = func(p *Popup, chosen string) tea.Cmd {
				if _, err := agentsexecallowskill.Toggle(agentsexecallowskill.ScheduleName(chosen)); err != nil {
					p.subtitle = errorStyle.Render(fmt.Sprintf("trust %s: %v", chosen, err))
					return nil
				}
				fillAllowSchedules(p, values)
				return nil
			}
			fillAllowSchedules(p, values)
			return nil
		}
		p.enterAction = ""
		p.subtitle = "enter fires it now  d deletes it"
		p.options, p.optionTail, p.values = labels, tails, values
		p.onEnter = nil
		p.onConfirm = func(chosen string) any {
			_, name, _ := strings.Cut(chosen, ":")
			return ScheduleTestPick{skill: name}
		}
		p.onDelete = func(chosen string) any {
			kind, name, _ := strings.Cut(chosen, ":")
			return ScheduleRemovePick{kind: kind, skill: name}
		}
		return nil
	}
	popup.onTab(popup)
	return popup
}

func fillAllowSchedules(p *Popup, entries []string) {
	var names []string
	for _, one := range entries {
		_, name, _ := strings.Cut(one, ":")
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	slices.Sort(names)

	allowed := agentsexecallowskill.Load()
	settings := make([]string, len(names))
	for i, name := range names {
		settings[i] = hintStyle.Render("auto")
		if allowed[agentsexecallowskill.ScheduleName(name)] {
			settings[i] = okayStyle.Render("trust")
		}
	}
	p.subtitle = "trusted schedules pass every read and write without asking when they fire; only sudo still asks  " + filesystem.TrustSkillPath
	p.options = optionColumn(names, settings)
	p.values = names
	p.cursor = min(p.cursor, len(names)-1)
}

func (t TUI) scheduleOptions() (labels, tails, values []string) {
	crons := listCronEntries()
	tasks := listTaskEntries()

	fields := make([]string, 0, len(crons)+len(tasks))
	names := make([]string, 0, len(crons)+len(tasks))
	tails = make([]string, 0, len(crons)+len(tasks))
	values = make([]string, 0, len(crons)+len(tasks))

	add := func(field, name, sessionID, kind string) {
		fields = append(fields, field)
		names = append(names, name)
		values = append(values, kind+":"+name)
		tail := ""
		if sessionID == t.currentSessionID {
			tail = systemStyle.Render("[current]")
		}
		tails = append(tails, tail)
	}

	for _, one := range crons {
		add(one.Expression, one.Skill, one.SessionID, "cron")
	}
	for _, one := range tasks {
		add(one.At.Local().Format("2006-01-02 15:04"), one.Skill, one.SessionID, "task")
	}

	return scheduleLabels(fields, names), tails, values
}
