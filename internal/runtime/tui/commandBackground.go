package tui

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/tools/interactive"
)

func backgroundCancelPopup(sessionID string) *Popup {
	legs := slices.DeleteFunc(interactive.ListRunningBackground(sessionID), func(leg interactive.RunningLeg) bool { return leg.FollowUp })
	if len(legs) == 0 {
		return nil
	}
	options := []string{"No"}
	values := []string{""}
	for i, leg := range legs {
		options = append(options, cleanText(leg.Description)+"  "+leg.ID)
		values = append(values, strconv.Itoa(i))
	}
	if len(legs) > 1 {
		options = append(options, "All")
		values = append(values, "all")
	}
	return &Popup{
		kind:     popupSingleSelect,
		title:    "Cancel background task?",
		subtitle: fmt.Sprintf("%d running", len(legs)),
		options:  options,
		values:   values,
		reload: func(t TUI) (TUI, tea.Cmd) {
			t.popup = backgroundCancelPopup(sessionID)
			return t, nil
		},
		onConfirm: func(chosen string) any {
			pick := BackgroundCancelPick{session: sessionID}
			switch chosen {
			case "":
			case "all":
				pick.legs = legs
			default:
				if i, err := strconv.Atoi(chosen); err == nil && i < len(legs) {
					pick.legs = legs[i : i+1]
				}
			}
			return pick
		},
	}
}

func (t TUI) openBackgroundCancelConfirm(pick BackgroundCancelPick) (TUI, tea.Cmd) {
	subtitle := fmt.Sprintf("all %d running background tasks", len(pick.legs))
	if len(pick.legs) == 1 {
		subtitle = cleanText(pick.legs[0].Description) + "  " + pick.legs[0].ID
	}
	t.popup = &Popup{
		kind:     popupSingleSelect,
		title:    "Are you sure? Its output will be discarded.",
		subtitle: subtitle,
		options:  []string{"No", "Yes  cancel it"},
		values:   []string{"no", "yes"},
		onConfirm: func(chosen string) any {
			if chosen != "yes" {
				return nil
			}
			pick.confirmed = true
			return pick
		},
	}
	return t, nil
}

func cancelBackground(pick BackgroundCancelPick) tea.Cmd {
	client := ipcClient.Load()
	if client == nil {
		return notice(msgWarn("daemon offline") + "\n")
	}
	for _, leg := range pick.legs {
		if err := client.CancelBackground(pick.session, leg.JobID, leg.ID); err != nil {
			return notice(msgError(err.Error()) + "\n")
		}
	}
	return notice(msgLog(fmt.Sprintf("canceled %d background task(s)", len(pick.legs))) + "\n")
}

type backgroundPoll struct{}

func pollBackground() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return backgroundPoll{} })
}

func (t TUI) refreshBackground() (TUI, tea.Cmd) {
	idle := !t.running && !t.connecting && t.backgroundRunning == 0
	t.backgroundRunning = len(interactive.ListRunningBackground(t.currentSessionID))
	if idle && t.backgroundRunning > 0 {
		return t, tea.Batch(pollBackground(), t.spinner.Tick)
	}
	return t, pollBackground()
}

func (t TUI) commandBackground() (TUI, tea.Cmd, bool) {
	sessionID := t.currentSessionID
	legs := interactive.ListRunningBackground(sessionID)
	if len(legs) == 0 {
		t.popup = &Popup{
			kind:        popupSingleSelect,
			title:       "/background",
			styledLines: []string{hintStyle.Render("  no running background task")},
		}
		return t, nil, true
	}
	options := make([]string, 0, len(legs))
	values := make([]string, 0, len(legs))
	for i, leg := range legs {
		options = append(options, cleanText(leg.Description)+"  "+leg.ID)
		values = append(values, strconv.Itoa(i))
	}
	t.popup = &Popup{
		kind:     popupSingleSelect,
		title:    "/background",
		subtitle: fmt.Sprintf("%d running", len(legs)),
		options:  options,
		values:   values,
		onConfirm: func(chosen string) any {
			i, err := strconv.Atoi(chosen)
			if err != nil || i >= len(legs) {
				return nil
			}
			return BackgroundLogPick{session: sessionID, leg: legs[i]}
		},
	}
	return t, nil, true
}

func (t TUI) openBackgroundLog(pick BackgroundLogPick) (TUI, tea.Cmd) {
	title := "/background  " + cleanText(pick.leg.Description)
	return t.openLogPopup(title, filesystem.BackgroundLogPath(pick.session, pick.leg.ID), "no output yet  the task may have finished"), nil
}
