package subagent

import (
	"context"
	"fmt"
	"io"
	"strings"

	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"

	execsubagent "github.com/pardnchiu/agenvoy/internal/agents/exec/subagent"
	"github.com/pardnchiu/agenvoy/internal/tools/interactive"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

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
