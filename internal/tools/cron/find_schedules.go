package cron

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func registFindSchedules() {
	toolregister.Regist(toolregister.Def{
		Name:        "find_schedules",
		SystemUse:   true,
		AlwaysAllow: true,
		Concurrent:  true,
		Description: `This session's scheduled runs, each bound to a scheduler skill: what is queued as one-shot tasks, recurring crons, or both.
Use for "what's scheduled", "is that recurring job still on", and to get the skill_name before write_schedule.
A dry-run request → find the name here, read its SKILL.md and run the steps now; never answer "run /sched-X in the TUI". Moving, cancelling or creating one → write_schedule.`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"target": map[string]any{
					"type":        "string",
					"enum":        []string{"task", "cron", "all"},
					"description": "Which kind of entry. task: one-shot fire time. cron: recurring schedule. all: both.",
					"default":     "all",
				},
			},
		},
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Target string `json:"target"`
			}
			if len(args) > 0 {
				if err := json.Unmarshal(args, &params); err != nil {
					return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
				}
			}

			target := strings.ToLower(strings.TrimSpace(params.Target))
			if target == "" {
				target = "all"
			}
			if target != "task" && target != "cron" && target != "all" {
				return "", msg.New(msg.Invalid, "target", "must be 'task', 'cron', or 'all' (got %q)", target)
			}
			return listSchedule(e, target)
		},
	})
}
