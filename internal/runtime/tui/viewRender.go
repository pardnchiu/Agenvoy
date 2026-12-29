package tui

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/reflow/wordwrap"
	"github.com/muesli/reflow/wrap"

	agenttypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	"github.com/pardnchiu/agenvoy/internal/runtime"
	"github.com/pardnchiu/agenvoy/internal/tools/interactive"
	"github.com/pardnchiu/agenvoy/internal/utils"
)

var (
	mdHeadingRe    = regexp.MustCompile(`(?m)^(#{1,6})\s+(.+)`)
	mdBoldRe       = regexp.MustCompile(`\*\*(.+?)\*\*`)
	mdItalicRe     = regexp.MustCompile(`\*([^\s*](?:[^*]*[^\s*])?)\*`)
	mdBlockquoteRe = regexp.MustCompile(`(?m)^>\s?(.*)`)
	htmlTagRe      = regexp.MustCompile("`[^`\n]*`|" + `\\[<>]|<(https?://[^\s<>\x00-\x1f\x7f]+)>|<[^>]*>`)
	mdLinkRe       = regexp.MustCompile("`[^`\n]*`|" + `\x1b\]8;;[^\x07]+\x07.*?\x1b\]8;;\x07|!?\[((?:[^\[\]\n]|\[[^\[\]\n]*\])+)\]\((https?://(?:[^\s()\x00-\x1f\x7f]|\([^\s()\x00-\x1f\x7f]*\))+)(?:[ \t]+"[^"\n]*")?\)|(https?://[A-Za-z0-9\-._~:/?#\[\]@!$&'()*+,;=%]+)`)
	linkMarkRe     = regexp.MustCompile(`\x1b\[24m\x1b\]8;;\x07|\x1b\]8;;[^\x07]+\x07\x1b\[4m`)
	linkSlotRe     = regexp.MustCompile(`\x1b\[(\d+)y`)
)

const (
	linkClose    = "\x1b[24m\x1b]8;;\x07"
	escapedLeft  = "\ue000"
	escapedRight = "\ue001"
)

var unescapeAngles = strings.NewReplacer(escapedLeft, "<", escapedRight, ">")

func stripTags(s string, autolink func(string) string) string {
	return htmlTagRe.ReplaceAllStringFunc(s, func(match string) string {
		switch {
		case match[0] == '`':
			return match
		case match == `\<`:
			return escapedLeft
		case match == `\>`:
			return escapedRight
		}
		if url := htmlTagRe.FindStringSubmatch(match)[1]; url != "" {
			return autolink(url)
		}
		return ""
	})
}

const defaultWrapWidth = 80

func renderLinks(s string) string {
	return mdLinkRe.ReplaceAllStringFunc(s, func(match string) string {
		m := mdLinkRe.FindStringSubmatch(match)
		tail := ""
		if bare := m[3]; bare != "" && linksSupported {
			link := trimBareURL(bare)
			m[1], m[2], tail = link, link, bare[len(link):]
		}
		if m[2] == "" {
			return match
		}
		if !linksSupported {
			if m[1] == m[2] {
				return m[1]
			}
			return m[1] + " (" + strings.ReplaceAll(m[2], "*", "%2A") + ")"
		}
		return hyperlink(m[1], m[2]) + tail
	})
}

func hyperlink(label, target string) string {
	var url strings.Builder
	for _, c := range []byte(target) {
		if c == '*' || c > '~' {
			fmt.Fprintf(&url, "%%%02X", c)
		} else {
			url.WriteByte(c)
		}
	}
	return ansi.SetHyperlink(url.String()) + "\x1b[4m" + label + linkClose
}

func trimBareURL(url string) string {
	for {
		trimmed := strings.TrimRight(url, ".,;:!?'*")
		if strings.HasSuffix(trimmed, ")") && strings.Count(trimmed, ")") > strings.Count(trimmed, "(") {
			trimmed = strings.TrimSuffix(trimmed, ")")
		}
		if strings.HasSuffix(trimmed, "]") && strings.Count(trimmed, "]") > strings.Count(trimmed, "[") {
			trimmed = strings.TrimSuffix(trimmed, "]")
		}
		if trimmed == url {
			return url
		}
		url = trimmed
	}
}

func wrapKeepingLinks(s string, wrapFn func(string) string) string {
	marks := []string{linkClose}
	s = linkMarkRe.ReplaceAllStringFunc(s, func(mark string) string {
		if mark == linkClose {
			return "\x1b[0y"
		}
		marks = append(marks, mark)
		return "\x1b[" + strconv.Itoa(len(marks)-1) + "y"
	})
	s = wrapFn(s)
	if len(marks) == 1 {
		return s
	}

	lines := strings.Split(s, "\n")
	current := 0
	for i, line := range lines {
		prefix := ""
		if current > 0 {
			prefix = marks[current]
		}
		line = linkSlotRe.ReplaceAllStringFunc(line, func(slot string) string {
			index, err := strconv.Atoi(slot[2 : len(slot)-1])
			if err != nil || index >= len(marks) {
				return ""
			}
			current = index
			return marks[current]
		})
		if current > 0 {
			line += linkClose
		}
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n")
}

func wordWrap(s string, width int) string {
	return wrapKeepingLinks(s, func(s string) string {
		f := &wordwrap.WordWrap{Limit: width, Newline: []rune{'\n'}, KeepNewlines: true}
		_, _ = f.Write([]byte(s))
		_ = f.Close()
		return f.String()
	})
}

func wrapText(s string, width int) string {
	if width <= 0 {
		width = defaultWrapWidth
	}
	width = max(width, 10)
	return wrapLines(wordWrap(s, width), width)
}

func wrapLines(s string, width int) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if lipgloss.Width(line) > width {
			lines[i] = wrapKeepingLinks(line, func(s string) string { return wrap.String(s, width) })
		}
	}
	return strings.Join(lines, "\n")
}

const tableBoxChars = "┌┬┐├┼┤└┴┘│─"

func wrapProse(s string, width int) string {
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		if strings.ContainsAny(line, tableBoxChars) {
			continue
		}
		lines[i] = wrapText(line, width)
	}
	return strings.Join(lines, "\n")
}

func toPureText(s string) string {
	s = mdBoldRe.ReplaceAllString(s, "$1")
	s = stripTags(s, func(url string) string { return url })
	return unescapeAngles.Replace(s)
}

func renderMarkdown(s string, width int) string {
	s = stripTags(s, func(url string) string {
		if linksSupported {
			return hyperlink(url, url)
		}
		return url
	})
	s = renderTables(s, width)
	s = renderLinks(s)
	s = mdBlockquoteRe.ReplaceAllStringFunc(s, func(match string) string {
		m := mdBlockquoteRe.FindStringSubmatch(match)
		content := mdBoldRe.ReplaceAllString(m[1], "$1")
		content = mdItalicRe.ReplaceAllString(content, "$1")
		return systemStyle.Render("▎ " + content)
	})
	s = mdBoldRe.ReplaceAllStringFunc(s, func(match string) string {
		return userStyle.Bold(true).Render(match[2 : len(match)-2])
	})
	s = mdItalicRe.ReplaceAllString(s, "$1")
	s = mdHeadingRe.ReplaceAllStringFunc(s, func(match string) string {
		m := mdHeadingRe.FindStringSubmatch(match)
		return okayStyle.Bold(true).Render(m[2])
	})
	return unescapeAngles.Replace(s)
}

func isTableSep(line string) bool {
	trimmed := strings.TrimSpace(line)
	if !strings.Contains(trimmed, "|") {
		return false
	}
	dashes := 0
	for _, c := range trimmed {
		switch c {
		case '-':
			dashes++
		case '|', ':', ' ':
		default:
			return false
		}
	}
	return dashes >= 3
}

func splitTableRow(line string) []string {
	runes := []rune(line)
	var cells []string
	var cur strings.Builder
	for i := 0; i < len(runes); i++ {
		switch {
		case runes[i] == '\\' && i+1 < len(runes) && runes[i+1] == '|':
			cur.WriteRune('|')
			i++
		case runes[i] == '|':
			cells = append(cells, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(runes[i])
		}
	}
	cells = append(cells, cur.String())
	return cells
}

func parseTableCells(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	cells := splitTableRow(line)
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
	}
	return cells
}

func cleanTableCell(s string) string {
	s = renderLinks(s)
	s = mdBoldRe.ReplaceAllString(s, "$1")
	s = mdItalicRe.ReplaceAllString(s, "$1")
	return s
}

func renderTables(s string, width int) string {
	lines := strings.Split(s, "\n")
	var out []string
	i := 0
	for i < len(lines) {
		if i+1 < len(lines) && strings.Contains(lines[i], "|") && isTableSep(lines[i+1]) {
			end := i + 2
			for end < len(lines) && strings.Contains(lines[end], "|") && !isTableSep(lines[end]) {
				end++
			}
			header := parseTableCells(lines[i])
			var rows [][]string
			for j := i + 2; j < end; j++ {
				rows = append(rows, parseTableCells(lines[j]))
			}
			out = append(out, buildTable(header, rows, width))
			i = end
			continue
		}
		out = append(out, lines[i])
		i++
	}
	return strings.Join(out, "\n")
}

const tableColMinWidth = 3

func buildTable(header []string, rows [][]string, termWidth int) string {
	numCols := len(header)
	for _, row := range rows {
		if len(row) > numCols {
			numCols = len(row)
		}
	}
	for len(header) < numCols {
		header = append(header, "")
	}
	for i := range rows {
		for len(rows[i]) < numCols {
			rows[i] = append(rows[i], "")
		}
	}

	for i := range header {
		header[i] = cleanTableCell(header[i])
	}
	for i := range rows {
		for j := range rows[i] {
			rows[i][j] = cleanTableCell(rows[i][j])
		}
	}

	natural := make([]int, numCols)
	for i, h := range header {
		if w := lipgloss.Width(h); w > natural[i] {
			natural[i] = w
		}
	}
	for _, row := range rows {
		for i, cell := range row {
			if w := lipgloss.Width(cell); w > natural[i] {
				natural[i] = w
			}
		}
	}

	if termWidth <= 0 {
		termWidth = defaultWrapWidth
	}
	overhead := numCols*3 + 1
	available := termWidth - overhead

	totalNatural := 0
	for _, w := range natural {
		totalNatural += w
	}

	widths := make([]int, numCols)
	if available <= 0 || totalNatural <= available {
		copy(widths, natural)
	} else {
		for i, w := range natural {
			widths[i] = max(w*available/totalNatural, tableColMinWidth)
		}
	}

	b := func(s string) string { return hintStyle.Render(s) }

	var sb strings.Builder

	hLine := func(left, mid, right string) {
		sb.WriteString(b(left))
		for i, w := range widths {
			sb.WriteString(b(strings.Repeat("─", w+2)))
			if i < numCols-1 {
				sb.WriteString(b(mid))
			}
		}
		sb.WriteString(b(right))
	}

	writeRow := func(cells []string, bold bool) {
		cellLines := make([][]string, numCols)
		maxLines := 1
		for i, cell := range cells {
			lines := strings.Split(wrapLines(wordWrap(cell, widths[i]), widths[i]), "\n")
			cellLines[i] = lines
			maxLines = max(maxLines, len(lines))
		}
		for ln := 0; ln < maxLines; ln++ {
			if ln > 0 {
				sb.WriteByte('\n')
			}
			for i, w := range widths {
				var content string
				if ln < len(cellLines[i]) {
					content = cellLines[i][ln]
				}
				sb.WriteString(b("│"))
				pad := max(w-lipgloss.Width(content), 0)
				if bold {
					left := pad / 2
					right := pad - left
					sb.WriteString(strings.Repeat(" ", left+1))
					sb.WriteString(whiteStyle.Bold(true).Render(content))
					sb.WriteString(strings.Repeat(" ", right+1))
				} else {
					sb.WriteByte(' ')
					sb.WriteString(content)
					sb.WriteString(strings.Repeat(" ", pad+1))
				}
			}
			sb.WriteString(b("│"))
		}
	}

	hLine("┌", "┬", "┐")
	sb.WriteByte('\n')
	writeRow(header, true)
	sb.WriteByte('\n')
	hLine("├", "┼", "┤")

	for i, row := range rows {
		sb.WriteByte('\n')
		writeRow(row, false)
		if i < len(rows)-1 {
			sb.WriteByte('\n')
			hLine("├", "┼", "┤")
		}
	}

	sb.WriteByte('\n')
	hLine("└", "┴", "┘")

	return sb.String()
}

var (
	headerStyle = lipgloss.NewStyle()

	popupStyle = lipgloss.NewStyle().
			Padding(0, 1)

	textAreaStyle = lipgloss.NewStyle().
			Border(lipgloss.NormalBorder(), true, false, false, false).
			BorderForeground(colThink).
			Padding(0, 1, 0, 0)

	noticeFrameStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(colSystem).
				Padding(0, 1)
)

var asciiMarkLines = []string{
	"",
	"     ⣤⣿⣿⣿⣿⣿⣤",
	"   ⣤⣿⣿ ⠶ ⠶ ⣿⣿⣤",
	"  ⣿⣿⣿⣿  ⠶  ⣿⣿⣿⣿",
	"  ⣿⣿⣿⠛⣿⣿⣿⣿⣿⠛⣿⣿⣿",
	"  ⠛⠛  ⠛   ⠛  ⠛⠛",
}

const noticeMaxLines = 4

func lastLines(s string, limit int) string {
	lines := strings.Split(s, "\n")
	if len(lines) <= limit {
		return s
	}
	return strings.Join(lines[len(lines)-limit:], "\n")
}

func framedBlock(body string, width int, tag string, frame, line lipgloss.Style) string {
	rendered := frame.Width(width).Render(body)
	if tag == "" {
		return rendered
	}

	lines := strings.Split(rendered, "\n")
	last := len(lines) - 1
	fill := lipgloss.Width(lines[last]) - lipgloss.Width(tag) - 5
	if fill < 1 {
		return rendered
	}
	lines[last] = line.Render("╰"+strings.Repeat("─", fill)+" ") + tag + line.Render(" ─╯")
	return strings.Join(lines, "\n")
}

func noticeBlock(body string, offset, width int) string {
	lines := strings.Split(body, "\n")
	end := max(len(lines)-offset, 0)
	tag := textStyle.Render("Esc") + hintStyle.Render(":close")
	if len(lines) > noticeMaxLines {
		tag = textStyle.Render("Tab") + hintStyle.Render(":up  ") + tag
	}
	return framedBlock(strings.Join(lines[max(end-noticeMaxLines, 0):end], "\n"), width, tag,
		noticeFrameStyle, systemStyle)
}

func headerBlock(webui, discord, telegram, line, sessionID string, width int) string {
	const markCol = 18
	width = max(width, 1)
	session := hintStyle.Render("Session ID: ") + whiteStyle.Render(utils.ShortenSessionID(sessionID))

	showMark := width >= markCol+max(lipgloss.Width(session), lipgloss.Width(webui), lipgloss.Width(discord), lipgloss.Width(telegram), lipgloss.Width(line))
	textCol := width
	if showMark {
		textCol -= markCol
	}

	title := ansi.SetHyperlink("https://github.com/pardnchiu/Agenvoy") + whiteStyle.Bold(true).Render("Agenvoy") + ansi.ResetHyperlink() + " " + hintStyle.Render(runtime.CurrentVersion)
	copyright := hintStyle.Render("© 2026 ") + ansi.SetHyperlink("https://github.com/pardnchiu") + hintStyle.Render("Pardn Chiu") + ansi.ResetHyperlink()
	lines := []string{"", title + " " + copyright}
	if lipgloss.Width(lines[1]) > textCol {
		lines = []string{"", title, copyright}
	}
	for line := range strings.SplitSeq(ansi.Wrap("Your local agent that builds its own tools", textCol, ""), "\n") {
		lines = append(lines, hintStyle.Render(line))
	}
	lines = append(lines, session, "")

	lines = append(lines, strings.Split(ansi.Wrap(webui, textCol, ""), "\n")...)

	channels := slices.DeleteFunc([]string{discord, telegram, line}, func(status string) bool { return status == "" })
	if joined := strings.Join(channels, "   "); joined != "" && lipgloss.Width(joined) <= textCol {
		channels = []string{joined}
	}
	lines = append(lines, channels...)
	lines = append(lines, "")

	rows := make([]string, len(lines))
	if showMark {
		rows = make([]string, max(len(asciiMarkLines), len(lines)))
	}
	for i := range rows {
		if showMark {
			mark := ""
			if i < len(asciiMarkLines) {
				mark = asciiMarkLines[i]
			}
			rows[i] = whiteStyle.Render(mark + strings.Repeat(" ", max(markCol-lipgloss.Width(mark), 0)))
		}
		if i < len(lines) {
			rows[i] += ansi.Truncate(lines[i], textCol, "")
		}
	}
	return headerStyle.Render(strings.Join(rows, "\n"))
}

func messageBlock(str string, width int) string {
	bg, mark, markStyle := colUserBg, "❯ ", userStyle
	if command, ok := strings.CutPrefix(str, "!"); ok {
		bg, mark, markStyle = colShellBg, "$ ", errorStyle
		str = strings.TrimLeft(command, " \t")
	}
	lineStyle := lipgloss.NewStyle().Background(bg).Width(max(width, 1))
	lines := strings.Split(str, "\n")
	for i, line := range lines {
		prefix := markStyle.Bold(true).Background(bg).Render(mark)
		if i > 0 {
			prefix = lipgloss.NewStyle().Background(bg).Render("  ")
		}
		lines[i] = lineStyle.Render(prefix + whiteStyle.Background(bg).Render(line))
	}
	return strings.Join(lines, "\n")
}

func thinkingBlock(str string) string {
	var sb strings.Builder
	for i, line := range strings.Split(str, "\n") {
		if i > 0 {
			sb.WriteString("\n  ")
		} else {
			sb.WriteString(thinkStyle.Render("✻ "))
		}
		sb.WriteString(thinkStyle.Render(line))
	}
	return sb.String()
}

func messageRow(text, subagent string) string {
	prefix := systemStyle.Render("⏺ ")
	if strings.TrimSpace(subagent) != "" {
		prefix = warnStyle.Render("⏺ [" + subagent + "] ")
	}
	indent := "  "

	var sb strings.Builder
	first := true
	for line := range strings.SplitSeq(text, "\n") {
		if first {
			sb.WriteString(prefix)
			sb.WriteString(line)
			first = false
			continue
		}
		sb.WriteByte('\n')
		sb.WriteString(indent)
		sb.WriteString(line)
	}
	return sb.String()
}

func renderQuotaBadge(quota string) string {
	if quota = strings.TrimSpace(quota); quota == "" {
		return ""
	}
	parts := strings.Split(quota, "/")
	for i, part := range parts {
		style := okayStyle
		if percent, ok := strings.CutSuffix(part, "%"); ok {
			switch value, err := strconv.ParseFloat(percent, 64); {
			case err != nil:
			case value < 30:
				style = errorStyle
			case value < 50:
				style = skillStyle
			}
		}
		parts[i] = style.Render(part)
	}
	return hintStyle.Render("[") + strings.Join(parts, hintStyle.Render("/")) + hintStyle.Render("]")
}

func renderAgentEvent(ev agenttypes.Event, sessionLabel, cwd string, width int, finishedAt string) (string, bool) {
	ev = cleanEvent(ev)
	src := strings.TrimSpace(ev.Source)
	srcPrefix := ""
	if src != "" {
		srcPrefix = "[" + src + "] "
	}

	switch ev.Type {
	case agenttypes.EventAgentSelect:
		if ev.Source == "" {
			return "", false
		}
		return hintStyle.Render("  ⎿ " + srcPrefix + "selecting agent..."), true

	case agenttypes.EventAgentResult:
		return "", false

	case agenttypes.EventToolCall:
		if utils.HideToolEvent(ev.ToolName, ev.ToolArgs) {
			return "", false
		}
		bullet := "⏵"
		if ev.Source != "" {
			bullet = "  ⎿"
		}
		return buildToolLine(bullet, ev.Source, ev.ToolName, ev.ToolArgs, width), true

	case agenttypes.EventToolSkipped:
		return hintStyle.Render("  ⎿ " + srcPrefix + "skipped: " + utils.FormatToolEvent(ev.ToolName, ev.ToolArgs)), true

	case agenttypes.EventText:
		if ev.Source != "" {
			str := toPureText(utils.StripFileMarkers(ev.Text))
			if str == "" {
				return "", false
			}
			return hintStyle.Render("  ⎿ " + srcPrefix + oneLine(str)), true
		}
		str := renderMarkdown(utils.StripFileMarkers(ev.Text), width-2)
		if str == "" {
			return "", false
		}
		return messageRow(wrapProse(str, width-2), sessionLabel), true

	case agenttypes.EventReasoning:
		if src != "" {
			str := oneLine(toPureText(ev.Text))
			if str == "" {
				return "", false
			}
			return hintStyle.Render("  ⎿ " + srcPrefix + "✻ " + str), true
		}
		var kept []string
		for line := range strings.SplitSeq(toPureText(ev.Text), "\n") {
			if strings.TrimSpace(line) == "" {
				continue
			}
			kept = append(kept, strings.TrimRight(line, " \t"))
		}
		if len(kept) == 0 {
			return "", false
		}
		return thinkingBlock(wrapText(strings.Join(kept, "\n"), width-2)), true

	case agenttypes.EventUserInjected:
		text := strings.TrimSpace(ev.Text)
		if text == "" {
			return "", false
		}
		if summary, ok := strings.CutPrefix(text, interactive.BACKGROUND_SUMMARY_PREFIX); ok {
			return okayStyle.Render("⏺ ") + summary, true
		}
		return hintStyle.Render("❯ ") + okayStyle.Render(text), true

	case agenttypes.EventExecError:
		return errorStyle.Render("  ⎿ " + srcPrefix + "error: " + ev.ToolName + " — " + ev.Text), true

	case agenttypes.EventError:
		if ev.Err == nil {
			return "", false
		}
		return errorStyle.Render("  ⎿ " + srcPrefix + fmt.Sprintf("error: %v", ev.Err)), true

	case agenttypes.EventHookLog:
		return okayStyle.Render("⏺ ") + strings.ReplaceAll(wrapText(ev.Text, width-2), "\n", "\n  "), true

	case agenttypes.EventSummaryGenerate:
		return hintStyle.Render("⏵ " + srcPrefix + "summarizing..."), true

	case agenttypes.EventCompact:
		target := "tool history"
		if ev.Text == "history" {
			target = "conversation history"
		}
		return hintStyle.Render("⏵ " + srcPrefix + "Compact(" + target + ")"), true

	case agenttypes.EventDone:
		footer := utils.FormatEventFooter(ev.Duration, ev.OutputElapsed, ev.Usage, finishedAt)
		if sessionLabel != "" {
			if footer != "" {
				footer += "\n    [" + sessionLabel + "]"
			} else {
				footer = "[" + sessionLabel + "]"
			}
		}
		if footer == "" {
			return "", false
		}
		line := hintStyle.Render("  ⎿ "+footer) + "\n"
		if ev.WorkDir != "" && cwd != "" && ev.WorkDir != cwd {
			line += hintStyle.Render("  ⎿ "+ev.WorkDir) + "\n"
		}
		return line, true
	}

	return "", false
}

var (
	diffOldStyle = lipgloss.NewStyle().Background(lipgloss.Color("#400000")).Foreground(lipgloss.Color("#FFFFFF"))
	diffNewStyle = lipgloss.NewStyle().Background(lipgloss.Color("#002a00")).Foreground(lipgloss.Color("#FFFFFF"))
)

func rowLabel(row, offset int) string {
	if row <= 0 {
		return ""
	}
	return strconv.Itoa(row+offset) + " "
}

func diffCell(line string, width int) string {
	s := "  " + strings.ReplaceAll(line, "\t", "    ")
	if lipgloss.Width(s) <= width {
		return padToWidth(s, width)
	}

	var sb strings.Builder
	used := 0
	for _, r := range s {
		w := lipgloss.Width(string(r))
		if used+w > width-1 {
			break
		}
		sb.WriteRune(r)
		used += w
	}
	return padToWidth(sb.String()+"...", width)
}

func padToWidth(s string, width int) string {
	if w := lipgloss.Width(s); width > w {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

func optionColumn(keys, details []string) []string {
	width := 0
	for _, key := range keys {
		width = max(width, lipgloss.Width(key)+2)
	}

	out := make([]string, 0, len(keys))
	for i, key := range keys {
		detail := ""
		if i < len(details) {
			detail = details[i]
		}
		out = append(out, strings.TrimRight(padToWidth(key, width)+detail, " "))
	}
	return out
}

func buildToolLine(bullet, source, name, args string, width int) string {
	if width <= 0 {
		width = defaultWrapWidth
	}
	src := strings.TrimSpace(source)
	srcPrefix := ""
	if src != "" {
		srcPrefix = "[" + src + "] "
	}
	line := bullet + " " + srcPrefix + utils.FormatToolEvent(name, args)
	style := hintStyle
	if utils.IsSubagentInvoke(name, args) {
		style = okayStyle
	}
	header := style.Render(line)

	switch name {
	case "write_file", "write_tool", "write_skill", "write_hook":
		hunks := utils.FormatPatchDiff(args)
		if len(hunks) == 0 {
			return writeDiffLine(header, args, width)
		}
		var sb strings.Builder
		sb.WriteString(header)
		remaining := 32
		for i, h := range hunks {
			if remaining <= 0 {
				break
			}
			if i > 0 {
				sb.WriteByte('\n')
			}
			for j, l := range h.OldLines[:min(len(h.OldLines), 16, remaining)] {
				sb.WriteByte('\n')
				sb.WriteString(diffOldStyle.Render(padToWidth("  - "+rowLabel(h.Row, j)+l, width)))
				remaining--
			}
			for j, l := range h.NewLines[:min(len(h.NewLines), remaining)] {
				sb.WriteByte('\n')
				sb.WriteString(diffNewStyle.Render(padToWidth("  + "+rowLabel(h.Row, j)+l, width)))
				remaining--
			}
		}
		return sb.String()

	}

	return header
}

func writeDiffLine(header, args string, width int) string {
	lines := utils.FormatWriteDiff(args)
	if len(lines) == 0 {
		return header
	}
	var sb strings.Builder
	sb.WriteString(header)
	for _, l := range lines[:min(len(lines), 16)] {
		sb.WriteByte('\n')
		sb.WriteString(diffNewStyle.Render(padToWidth("  + "+l, width)))
	}
	return sb.String()
}

func oneLine(s string) string {
	r := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ")
	return r.Replace(s)
}
