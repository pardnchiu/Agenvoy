package subagent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"strings"

	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	execsubagent "github.com/pardnchiu/agenvoy/internal/agents/exec/subagent"
	"github.com/pardnchiu/agenvoy/internal/tools/interactive"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func registBackgroundSubagents() {
	properties := invokeProperties()
	maps.Copy(properties, interactive.BackgroundGoalProperties())
	properties["timeout_min"] = map[string]any{
		"type":        "integer",
		"description": fmt.Sprintf("Minutes before the leg is stopped and reported as failed, 1-%d. Set it near the expected research time so a stuck leg fails early instead of holding the task for the full window.", configs.MAX_BACKGROUND_TIMEOUT_MIN),
		"minimum":     1,
		"maximum":     configs.MAX_BACKGROUND_TIMEOUT_MIN,
		"default":     configs.MAX_BACKGROUND_TIMEOUT_MIN,
	}

	toolregister.Regist(toolregister.Def{
		Name:        "invoke_background",
		AlwaysAllow: true,
		Concurrent:  true,
		Description: fmt.Sprintf(`Starts a subtask in its own session in the background and returns a task id at once. Legs started in the same turn form one group: while this task is open each finished leg's report arrives here; once it has ended, the group runs objective + next as its own task when all of its legs finish.
Use when any leg of one dispatch could take over %d minutes (multi-source research, broad data gathering); when the same kind of task fans out over different folders or targets, e.g. one /wiki-generate per folder; or when the user asks for the background ("run it in the background", "take your time", "let me know when it's done"), which always runs here. When the user's ask continues after the gathering ("then push the summary to telegram", "compile it into a report"), put that action in next. Start every leg of a group in the same turn so they share one objective and next. At most %d background tasks run per session, run_command with background: true included.
Anything else, including a named-agent lookup → invoke_subagent.`, configs.BACKGROUND_THRESHOLD_MIN, configs.MAX_BACKGROUND_TASKS),
		Parameters: map[string]any{
			"type":       "object",
			"properties": properties,
			"required":   []string{"task", "model"},
		},
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params invokeParams
			if err := json.Unmarshal(args, &params); err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
			}
			return invokeSubagent(ctx, e, params, true)
		},
	})
}

func startBackground(ctx context.Context, e *tooltypes.Executor, params invokeParams, task, sessionID, model, reasoning string, excludeTools []string, ignoreHistory bool) (string, error) {
	description := strings.TrimSpace(params.ReportName)
	if description == "" {
		description = go_pkg_utils.TruncateString(task, 48)
	}
	systemPrompt := strings.TrimSpace(params.SystemPrompt)
	goal := interactive.BackgroundGoal{Objective: params.Objective, Next: params.Next}
	id, err := interactive.StartBackground(ctx, e.SessionID, e.PendingTask, e.BackgroundGroup, e.WorkDir, goal, "sub", description, func(ctx context.Context, _ func(string), log io.Writer) string {
		output, err := execsubagent.Exec(execsubagent.WithBackground(ctx, params.TimeoutMin, log), task, sessionID, model, reasoning, systemPrompt, excludeTools, ignoreHistory, false)
		if err != nil {
			return "failed: " + err.Error()
		}
		saved, err := saveReport(output, params.ReportName)
		if err != nil {
			return "failed: " + err.Error()
		}
		return saved
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("background leg %s started. Keep working; its report arrives in this task while it is open. If this task ends first, the group runs its objective and next step on its own once every leg finishes.", id), nil
}
