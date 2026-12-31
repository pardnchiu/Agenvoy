package tui

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/reflow/truncate"

	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"

	"github.com/pardnchiu/agenvoy/internal/agents/exec/fast"
	"github.com/pardnchiu/agenvoy/internal/agents/exec/guide"
	agenttypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	"github.com/pardnchiu/agenvoy/internal/locale"
	configbot "github.com/pardnchiu/agenvoy/internal/session/config/bot"
)

func (t TUI) View() string {
	if t.quitting {
		return ""
	}
	if t.popup != nil && t.popupOnScreen {
		return t.viewPopup()
	}
	return t.viewIdle()
}

func (t TUI) viewIdle() string {
	width := t.width
	if width < 20 {
		width = 80
	}

	var fastMode string
	if fast.IsEnabled() {
		fastMode = systemStyle.Render("[fast]")
	}

	var guideMode string
	if guide.IsEnabled() {
		if name := guide.Name(t.cwd); name != "" {
			guideMode = warnStyle.Render("[" + name + "]")
		}
	}
	cwd := hintStyle.Render(" " + t.shortCwd())

	var confirmMode string
	switch t.mode {
	case agenttypes.MODE_TRUST:
		confirmMode = errorStyle.Render("⚠ trust") + guideMode + cwd
	case agenttypes.MODE_AUTO:
		confirmMode = skillStyle.Render("⏵⏵ auto") + guideMode + cwd
	default:
		confirmMode = okayStyle.Render("⏸ safe") + guideMode + cwd
	}

	var top string
	if t.running {
		if block := t.viewThinking(); block != "" {
			top = block + "\n"
		}
	}

	if t.selector != nil {
		top += renderCmdSelector(t.selector) + "\n"
	}

	if t.backgroundRunning > 0 {
		line := warnStyle.Render(fmt.Sprintf("%s %d background task(s) running", t.spinner.View(), t.backgroundRunning))
		if !t.running {
			line += " " + hintStyle.Render("(esc to cancel)")
		}
		top += line + "\n"
	}

	if t.notice != "" {
		top += noticeBlock(t.notice, t.noticeOffset, width-4) + "\n"
	}

	boxStyle, lineStyle := textAreaStyle, thinkStyle
	if t.bashMode || strings.HasPrefix(t.textarea.Value(), "!") {
		boxStyle, lineStyle = textAreaStyle.BorderForeground(colError), errorStyle
		t.textarea.FocusedStyle.Text = errorStyle
		t.textarea.Focus()
		t.textarea.SetPromptFunc(2, func(lineIdx int) string {
			if lineIdx == 0 {
				return errorStyle.Render("$ ")
			}
			return "  "
		})
	}
	box := boxStyle.Width(width - 1).Render(t.textarea.View())
	boxWidth := lipgloss.Width(box)
	bottom := lineStyle.Render(strings.Repeat("─", boxWidth))
	if model := t.modelTag(); model != "" {
		tag := " " + model + " "
		if fill := boxWidth - lipgloss.Width(tag) - 1; fill >= 1 {
			bottom = lineStyle.Render(strings.Repeat("─", fill)) + tag + lineStyle.Render("─")
		}
	}

	if t.connecting {
		return top + box + "\n" + bottom + "\n  " + systemStyle.Render(t.spinner.View()+" Connecting")
	}

	status := "  " + fastMode + confirmMode
	var right string
	if t.quotaLoading {
		right = t.spinner.View() + " " + hintStyle.Render("/usage")
	} else if t.quotaText != "" {
		right = hintStyle.Render(quotaLabel(t.quotaModel)+" ") + renderQuotaBadge(t.quotaText)
	}
	if right != "" {
		if limit := boxWidth - lipgloss.Width(right) - 1; limit > 0 {
			status = truncate.StringWithTail(status, uint(limit), "...")
			status += strings.Repeat(" ", boxWidth-lipgloss.Width(status)-lipgloss.Width(right)) + right
		}
	}

	return top + box + "\n" + bottom + "\n" + status
}

func (t TUI) viewThinking() string {
	var sb strings.Builder
	for _, line := range t.toolBuf {
		sb.WriteString(line)
		sb.WriteByte('\n')
	}
	for _, name := range t.subOrder {
		block, ok := t.subBuf[name]
		if !ok {
			continue
		}
		sb.WriteString(block.render(name, t.width))
		sb.WriteByte('\n')
	}

	for _, line := range t.toolLog {
		sb.WriteString(hintStyle.Render(go_pkg_utils.TruncateString("  "+line, max(t.width-4, 32))))
		sb.WriteByte('\n')
	}

	verb := activityVerb(t.activity)
	elapsed := formatTime(int(time.Since(t.runStartedAt).Seconds()))

	detail := []string{
		elapsed,
		"esc to interrupt",
	}

	sb.WriteString(systemStyle.Render(t.spinner.View()))
	sb.WriteString(" ")
	sb.WriteString(systemStyle.Render(verb + "..."))
	sb.WriteString(" ")
	sb.WriteString(hintStyle.Render("(" + strings.Join(detail, "  ") + ")"))

	if block := renderTodoList(t.todos, systemStyle.Render(t.spinner.View())); block != "" {
		sb.WriteString("\n\n")
		sb.WriteString(block)
	}
	if block := renderWaitBlock(t.pendingSteer); block != "" {
		sb.WriteString("\n\n")
		sb.WriteString(block)
	}
	return sb.String()
}

func (t TUI) shortCwd() string {
	cwd := t.cwd
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		switch {
		case cwd == home:
			return "~"
		case strings.HasPrefix(cwd, home+"/"):
			return "~" + cwd[len(home):]
		}
	}
	return cwd
}

func splitOptStyle(s string) (head, tail string) {
	trimmed := strings.TrimLeft(s, " ")
	lead := len(s) - len(trimmed)
	if idx := strings.Index(trimmed, "  "); idx >= 0 {
		return s[:lead+idx], s[lead+idx:]
	}
	return s, ""
}

func renderPopupTabs(p *Popup) string {
	cells := make([]string, len(p.tabs))
	for i, tab := range p.tabs {
		label := strings.TrimSuffix(tab, "-")
		if i == p.tabIdx {
			cells[i] = systemStyle.Render("● " + label)
			continue
		}
		cells[i] = hintStyle.Render("○ " + label)
	}
	return strings.Join(cells, "   ")
}

func fitAskText(p *Popup, width, height int) (string, string) {
	optionRows := 1
	if p.kind == popupSingleSelect || p.kind == popupMultiSelect {
		optionRows = max(len(p.options), 1)
	}
	footerRows := 2
	if len(p.questions) > 1 {
		footerRows++
	}
	budget := max(height-optionRows-footerRows-2, 1)

	titleLines := wrapPlain(p.title, width-2)
	subLines := wrapPlain(p.subtitle, width)
	titleMax := budget
	if len(subLines) > 0 && budget > 1 {
		titleMax = budget - 1
	}
	titleLines = clipLines(titleLines, titleMax, width)
	subLines = clipLines(subLines, budget-len(titleLines), width)
	return strings.Join(titleLines, "\n"), strings.Join(subLines, "\n")
}

func wrapPlain(text string, width int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	lines := strings.Split(lipgloss.NewStyle().Width(max(width, 10)).Render(text), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimRight(line, " ")
	}
	return lines
}

func clipLines(lines []string, limit, width int) []string {
	if limit <= 0 {
		return nil
	}
	if len(lines) <= limit {
		return lines
	}
	lines = lines[:limit]
	lines[limit-1] = truncate.StringWithTail(lines[limit-1]+" ...", uint(max(width, 10)), "...")
	return lines
}

func (t TUI) viewPopup() string {
	width := t.width
	if width < 20 {
		width = 80
	}
	p := t.popup
	if p == nil {
		return ""
	}

	title, subtitle := p.title, p.subtitle
	if len(p.questions) > 0 && t.height > 0 {
		title, subtitle = fitAskText(p, width-2, t.height)
	}

	header := ""
	switch {
	case len(p.tabs) > 1:
		header = renderPopupTabs(p)
	case len(p.restricted) > 0:
		header = errorStyle.Render("⚠ " + title)
	case title != "":
		header = systemStyle.Render("● " + strings.TrimPrefix(title, "/"))
	}
	divider := thinkStyle.Render(strings.Repeat("─", width))
	headerHeight := 0
	if header != "" {
		header = popupStyle.Width(width).Render(header) + "\n" + divider
	}
	if p.searchable && (p.kind == popupConfirm || p.kind == popupSingleSelect || p.kind == popupMultiSelect) {
		p.input.SetWidth(max(width-4, 20))
		if header != "" {
			header += "\n"
		}
		header += popupStyle.Width(width).Render(p.input.View()) + "\n" + divider
	}
	if header != "" {
		headerHeight = lipgloss.Height(header)
	}

	var body []string
	if p.explain != "" {
		body = append(body, textStyle.Render(p.explain), thinkStyle.Render(strings.Repeat("─", max(width-2, 1))))
	}
	showCommand := subtitle != "" && !(p.commandLine && len(p.restricted) > 0)
	if showCommand {
		if p.commandLine {
			body = append(body, hintStyle.Render(subtitle))
		} else {
			body = append(body, textStyle.Render(subtitle))
		}
	}
	if p.explain != "" && showCommand {
		body = append(body, "")
	}
	body = append(body, p.styledLines...)
	if p.status != "" {
		body = append(body, p.status)
	}
	diffWidth := max(width-6, 20)
	for _, dl := range p.diffLines {
		switch {
		case dl == "":
			body = append(body, "")
		case strings.HasPrefix(dl, "- "):
			body = append(body, diffOldStyle.Render(diffCell(dl, diffWidth)))
		default:
			body = append(body, diffNewStyle.Render(diffCell(dl, diffWidth)))
		}
	}
	trimTail := func() {
		for len(body) > 1 && strings.TrimSpace(body[len(body)-1]) == "" {
			body = body[:len(body)-1]
		}
	}
	var tail []string
	appendFooter := func(hint string) {
		if p.back != nil && p.kind != popupOAuth {
			hint = strings.NewReplacer("Esc:cancel", "Esc:back", "Esc:close", "Esc:back").Replace(hint)
		}
		if p.pendingId != "" {
			text := locale.GetAskUser()
			hint = strings.NewReplacer(
				"  Esc:cancel", "",
				":confirm", ":"+text.HintConfirm,
				":toggle", ":"+text.HintToggle,
				":newline", ":"+text.HintNewline,
				"(input hidden)", "("+text.HintHidden+")",
			).Replace(hint)
		}
		trimTail()
		tail = []string{renderFooter(hint)}
	}

	trimTail()
	body = append(body, "")

	listRows := func(visible int) int {
		if t.height <= 0 {
			return visible
		}
		used := lipgloss.Height(lipgloss.NewStyle().Width(width-2).Render(strings.Join(body, "\n"))) + 2 + headerHeight
		if len(p.questions) > 1 {
			used++
		}
		return max(t.height-used, 1)
	}

	switch p.kind {
	case popupConfirm, popupSingleSelect:
		if p.searchable && len(p.options) == 0 {
			body = append(body, hintStyle.Render("  no matching settings"))
		}
		total := len(p.options)
		visible := p.maxVisible
		if visible <= 0 && p.kind == popupSingleSelect {
			visible = cmdSelectorMaxVisible
		}
		visible = listRows(visible)
		if p.rawLines {
			visible = listRows(max(total, 1))
			p.visibleRows = visible
		}
		start, end := 0, total
		if visible > 0 && total > visible {
			if p.readOnly {
				start = min(p.cursor, total-visible)
				end = start + visible
			} else {
				start, end = windowRange(p.cursor, total, visible)
			}
		}
		maxLine := max(width-10, 32)
		for i := start; i < end; i++ {
			if p.rawLines {
				body = append(body, "  "+p.options[i])
				continue
			}
			opt := truncate.StringWithTail(p.options[i], uint(maxLine), "...")
			if p.loading != "" && i < len(p.values) && p.values[i] == p.loading {
				opt = t.spinner.View() + " " + opt
			}
			marker := "  "
			var line string
			if !p.readOnly && i == p.cursor {
				marker = systemStyle.Render("⏵ ")
				head, tail := splitOptStyle(opt)
				line = systemStyle.Render(head)
				if tail != "" {
					line += hintStyle.Render(tail)
				}
			} else if !p.readOnly {
				head, tail := splitOptStyle(opt)
				style := whiteStyle
				if i < len(p.values) && slices.Contains(p.mutedValues, p.values[i]) {
					style = hintStyle
				}
				line = style.Render(head)
				if tail != "" {
					line += hintStyle.Render(tail)
				}
			} else {
				line = hintStyle.Render(opt)
			}
			if i < len(p.optionTail) && p.optionTail[i] != "" {
				line += " " + p.optionTail[i]
			}
			body = append(body, marker+line)
		}
		action := "select"
		if p.pendingId != "" {
			action = "confirm"
		}
		if p.enterAction != "" {
			action = p.enterAction
		}
		hint := "Enter:" + action
		if p.pendingId == "" && p.onEnter == nil && p.onConfirm == nil && p.onOpen != nil {
			hint = ""
		}
		esc := "Esc:close"
		if p.pendingId != "" || p.onCancel != nil {
			esc = "Esc:cancel"
		}
		if p.searchable && p.input.Value() != "" {
			esc = "Esc:clear"
		}
		if p.readOnly {
			hint = ""
			esc = "Esc:close"
		}
		if p.deletable() {
			hint += "  d:delete"
		}
		if p.onTag != nil {
			hint += "  t:tier tag"
		}
		if p.onMove != nil {
			hint += "  w/s:fallback order"
		}
		if p.link() != "" {
			hint += "  o:" + p.openLabel
		}
		appendFooter(strings.TrimPrefix(hint+"  "+esc, "  "))

	case popupMultiSelect:
		if p.searchable && len(p.options) == 0 {
			body = append(body, hintStyle.Render("  no matches"))
		}
		total := len(p.options)
		visible := p.maxVisible
		if visible <= 0 {
			visible = cmdSelectorMaxVisible
		}
		visible = listRows(visible)
		start, end := windowRange(p.cursor, total, visible)
		maxLine := max(width-14, 32)
		for i := start; i < end; i++ {
			opt := truncate.StringWithTail(p.options[i], uint(maxLine), "...")
			cursor := "  "
			head, tail := splitOptStyle(opt)
			var line string
			if i == p.cursor {
				cursor = systemStyle.Render("⏵ ")
				line = systemStyle.Render(head)
			} else {
				line = whiteStyle.Render(head)
			}
			if tail != "" {
				line += hintStyle.Render(tail)
			}
			check := "[ ]"
			if p.multi[i] {
				check = systemStyle.Render("[x]")
			}
			body = append(body, fmt.Sprintf("%s%s %s", cursor, check, line))
		}
		hint := "Enter:confirm  Space:toggle  Esc:cancel"
		if p.pendingId == "" && p.onConfirm == nil && p.onToggle != nil {
			hint = "Space:toggle  Esc:close"
		}
		if p.searchable && p.input.Value() != "" {
			hint = strings.TrimSuffix(strings.TrimSuffix(hint, "Esc:cancel"), "Esc:close") + "Esc:clear"
		}
		appendFooter(hint)

	case popupText:
		p.input.SetWidth(max(width-10, 20))
		if p.multiline {
			p.input.SetHeight(listRows(6))
		}
		body = append(body, p.input.View())
		if p.multiline {
			appendFooter("Enter:newline  Ctrl+s:confirm  Esc:cancel")
		} else {
			appendFooter("Enter:confirm  Esc:cancel")
		}

	case popupSecret:
		p.input.SetWidth(max(width-10, 20))
		mask := strings.Repeat("•", len([]rune(p.input.Value())))
		secret := newPopupInput(mask, false)
		cursor := p.input.LineInfo().StartColumn + p.input.LineInfo().CharOffset
		secret.SetCursor(cursor)
		secret.SetWidth(max(width-10, 20))
		body = append(body, secret.View())
		appendFooter("Enter:confirm  Esc:cancel  (input hidden)")

	case popupOAuth:
		if p.oauth != nil && !p.oauth.deadline.IsZero() {
			left := max(time.Until(p.oauth.deadline), 0).Round(time.Second)
			body = append(body, skillStyle.Render(fmt.Sprintf("expires in %d:%02d", int(left.Minutes()), int(left.Seconds())%60)))
		}
		if p.oauth != nil {
			if p.oauth.url != "" {
				body = append(body, hintStyle.Render("url:  ")+textStyle.Render(p.oauth.url))
			}
			if p.oauth.deviceURL != "" {
				body = append(body, "", hintStyle.Render("or sign in from another device:"), hintStyle.Render("url:  ")+textStyle.Render(p.oauth.deviceURL))
			}
			if p.oauth.userCode != "" {
				body = append(body, hintStyle.Render("code: ")+systemStyle.Render(p.oauth.userCode))
			}
		}
		if p.oauth != nil && p.oauth.mcpServer != "" {
			appendFooter("Enter:re-open browser  p:paste redirect URL  Esc:cancel")
		} else if p.oauth != nil && p.oauth.codeInput {
			p.input.SetWidth(max(width-10, 20))
			body = append(body, hintStyle.Render("paste the code xAI shows, or the callback URL:"), p.input.View())
			appendFooter("Enter:submit code (empty: re-open browser)  Esc:cancel")
		} else {
			appendFooter("Enter:re-open browser  Esc:cancel")
		}
	}

	if p.progress != "" {
		tail = append(tail, hintStyle.Render(p.progress))
	}

	content := popupStyle.Width(width).Render(strings.Join(body, "\n"))
	if header != "" {
		content = header + "\n" + content
	}
	footer, footerHeight := "", 0
	if len(tail) > 0 {
		footer = divider + "\n" + popupStyle.Width(width).Render(strings.Join(tail, "\n"))
		footerHeight = lipgloss.Height(footer)
	}

	if gap := t.height - lipgloss.Height(content) - footerHeight; t.height > 0 && gap > 0 {
		content += strings.Repeat("\n", gap)
	}
	if footer == "" {
		return content
	}
	return content + "\n" + footer
}

func (t TUI) modelTag() string {
	sid := strings.TrimSpace(t.currentSessionID)
	if sid == "" {
		return ""
	}

	model, reasoning := configbot.GetModel(sid)
	modelPart := hintStyle.Render(model)
	if model != configbot.DefaultModel {
		modelPart = warnStyle.Render(model)
	}

	var reasonPart string
	switch reasoning {
	case "none", "low":
		reasonPart = okayStyle.Render(reasoning)
	case "high", "xhigh", "max":
		reasonPart = errorStyle.Render(reasoning)
	default:
		reasonPart = hintStyle.Render(reasoning)
	}
	return modelPart + hintStyle.Render("/") + reasonPart
}

func renderFooter(hint string) string {
	var items []string
	for item := range strings.SplitSeq(hint, "  ") {
		key, label, ok := strings.Cut(item, ":")
		if !ok {
			items = append(items, hintStyle.Render(item))
			continue
		}
		items = append(items, keyStyle.Render(key)+hintStyle.Render(":"+label))
	}
	return strings.Join(items, hintStyle.Render(" | "))
}
