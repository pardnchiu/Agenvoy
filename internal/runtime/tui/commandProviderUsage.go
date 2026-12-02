package tui

import (
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	execmodel "github.com/pardnchiu/agenvoy/internal/agents/exec/model"
	configbot "github.com/pardnchiu/agenvoy/internal/session/config/bot"
	"github.com/pardnchiu/agenvoy/internal/utils"
)

type QuotaModelPick struct {
	model string
}

func (t TUI) commandProviderUsage() (TUI, tea.Cmd, bool) {
	model := configbot.DefaultModel
	if t.currentSessionID != "" {
		model, _ = configbot.GetModel(t.currentSessionID)
	}
	if hasQuotaSource(model) {
		next, cmd := t.startQuota(model)
		return next, cmd, true
	}

	labels := []string{}
	values := []string{}
	for _, e := range execmodel.List() {
		if !hasQuotaSource(e.Name) {
			continue
		}
		label := quotaLabel(e.Name)
		if slices.Contains(labels, label) {
			continue
		}
		labels = append(labels, label)
		values = append(values, e.Name)
	}
	if len(labels) == 0 {
		return t, nil, true
	}

	t.popup = &Popup{
		kind:    popupSingleSelect,
		title:   "usage",
		options: labels,
		values:  values,
		onConfirm: func(chosen string) any {
			return QuotaModelPick{model: chosen}
		},
	}
	return t, nil, true
}

func (t TUI) startQuota(model string) (TUI, tea.Cmd) {
	ticking := t.running || t.connecting || t.backgroundRunning > 0 || t.quotaLoading
	t.quotaLoading = true
	if ticking {
		return t, loadQuota(model)
	}
	return t, tea.Batch(loadQuota(model), t.spinner.Tick)
}

func quotaLabel(model string) string {
	prov, name, _ := strings.Cut(model, "@")
	if prov == "agy" && !strings.HasPrefix(name, "gemini") {
		return "agy-claude"
	}
	return prov
}

func hasQuotaSource(model string) bool {
	prov, _, _ := strings.Cut(model, "@")
	return slices.ContainsFunc(utils.QuotaSources, func(source utils.QuotaSource) bool { return source.ID == prov })
}
