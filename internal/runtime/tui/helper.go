package tui

import (
	"fmt"
	"strings"
)

func activityVerb(activity string) string {
	switch {
	case activity == "":
		return "Thinking"

	case activity == "responding":
		return "Responsing"

	case activity == "selecting agent...":
		return "Selecting agent"

	case activity == "summarizing...":
		return "Summarizing"

	case activity == "shell":
		return "Running"

	case strings.HasPrefix(activity, "hook: "):
		return "Running hook " + strings.TrimPrefix(activity, "hook: ")

	case strings.HasPrefix(activity, "tool: "):
		tool := strings.TrimPrefix(activity, "tool: ")
		switch tool {
		case "read_files":
			return "Reading"

		case "write_file", "restore_file":
			return "Writing"

		case "store_error", "store_secret":
			return "Memorizing"

		case "run_command", "run_skill":
			return "Running"

		case "search_web", "read_history":
			return "Searching"

		case "fetch_page":
			return "Fetching"

		case "invoke_subagent":
			return "Delegating"

		case "find_files":
			return "Finding"

		case "calculate":
			return "Calculating"
		}
		return tool
	}
	return "Thinking"
}

func formatTime(secs int) string {
	if secs < 60 {
		return fmt.Sprintf("%ds", secs)
	}
	if secs < 3600 {
		return fmt.Sprintf("%dm%02ds", secs/60, secs%60)
	}
	return fmt.Sprintf("%dh%02dm", secs/3600, (secs%3600)/60)
}
