package sessionLog

import (
	"strings"
)

func Page(content, before string, limit int, live func(task string) bool) (page, next string) {
	lines := strings.Split(strings.TrimRight(content, "\n"), "\n")
	stamps := make([]string, len(lines))
	tasks := make([]string, len(lines))
	first := map[string]int{}
	settled := map[string]bool{}
	end := len(lines)
	for i, line := range lines {
		m := lineRegex.FindStringSubmatch(line)
		if len(m) < 6 {
			continue
		}
		if m[3] == "user" && !strings.HasPrefix(m[5], "[Resumed Task") {
			stamps[i] = m[1]
			if before != "" && m[1] == before {
				end = i
				break
			}
		}
		task := m[4]
		if task == "" {
			continue
		}
		tasks[i] = task
		if _, ok := first[task]; !ok {
			first[task] = i
		}
		switch m[3] {
		case "done", "canceled", "error":
			settled[task] = true
		}
	}
	if before != "" && end == len(lines) {
		return "", ""
	}

	oldest := end
	if before == "" {
		for task, at := range first {
			if at < oldest && !settled[task] && live(task) {
				oldest = at
			}
		}
	}
	start, turns := 0, 0
	for i := end - 1; i > 0; i-- {
		if tasks[i] != "" {
			oldest = min(oldest, first[tasks[i]])
		}
		if stamps[i] == "" {
			continue
		}
		turns++
		if turns >= limit && oldest >= i {
			start = i
			break
		}
	}
	if start < end {
		page = strings.Join(lines[start:end], "\n") + "\n"
	}
	if start > 0 {
		next = stamps[start]
	}
	return page, next
}
