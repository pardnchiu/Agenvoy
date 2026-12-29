package cron

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func registWriteSchedule() {
	toolregister.Regist(toolregister.Def{
		Name: "write_schedule",
		Description: `Changes this session's scheduled runs: move one to a new time or working directory (patch), cancel one (remove), or bind a scheduler skill to a time (write).
Use for "move my reminder to 9am", "run that schedule in ~/project", "cancel that schedule".
Creating a schedule → read_guides(topics=['cron_generate', 'skill_generate']) first, never mode=write directly; listing schedules or finding a skill_name → find_schedules.`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"mode": map[string]any{
					"type":        "string",
					"enum":        []string{"patch", "remove", "write"},
					"description": "patch: change an entry's time, path or both. remove: cancel it and move its skill to .Trash. write: the binding step of the cron_generate flow; its skill_name carries a hash only that flow produces, so a hand-made one always fails.",
				},
				"target": map[string]any{
					"type":        "string",
					"enum":        []string{"task", "cron"},
					"description": "Which kind of entry. task: one-shot fire time. cron: recurring schedule.",
				},
				"skill_name": map[string]any{
					"type":        "string",
					"description": "The scheduler skill's full name as find_schedules shows it, hash suffix included and no 'scheduler-' prefix, e.g. 'meeting-reminder-a3f9b2c1'.",
				},
				"time": map[string]any{
					"type":        "string",
					"description": "mode=write: required. mode=patch: the new time; omit to change only path. target=task, a future time: '+5m' / '+1h30m' (relative), '15:04' (later today only; no rollover to tomorrow), '2006-01-02 15:04' (local datetime), or RFC3339. target=cron: 5-field '{min} {hour} {dom} {mon} {dow}' e.g. '0 9 * * 1-5', a descriptor (@yearly @annually @monthly @weekly @daily @midnight @hourly), or '@every {duration}' (minimum 30s).",
				},
				"path": map[string]any{
					"type":        "string",
					"description": "Working directory the runs start in: an existing folder under $HOME, starting with / or ~/, e.g. '~/project'. mode=patch: the new folder; omit to keep the current one. mode=write: only when it differs from the current working directory, which is the default.",
				},
			},
			"required": []string{"mode", "target", "skill_name"},
		},
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Mode      string `json:"mode"`
				Target    string `json:"target"`
				SkillName string `json:"skill_name"`
				Time      string `json:"time"`
				Path      string `json:"path"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
			}

			mode := strings.ToLower(strings.TrimSpace(params.Mode))
			target := strings.ToLower(strings.TrimSpace(params.Target))
			skill := strings.TrimSpace(params.SkillName)

			if skill == "" {
				return "", msg.New(msg.Invalid, "skill_name", "required")
			}
			if target != "task" && target != "cron" {
				return "", msg.New(msg.Invalid, "target", "must be 'task' or 'cron' (got %q)", target)
			}

			switch mode {
			case "write":
				if strings.TrimSpace(params.Time) == "" {
					return "", msg.New(msg.Invalid, "time", "required when mode=write")
				}
				return writeSchedule(e, target, params.Time, params.Path, skill)
			case "patch":
				if strings.TrimSpace(params.Time) == "" && strings.TrimSpace(params.Path) == "" {
					return "", msg.New(msg.Invalid, "time", "mode=patch needs time, path or both")
				}
				return patchSchedule(target, params.Time, params.Path, skill)
			case "remove":
				return removeSchedule(ctx, e, target, skill)
			}
			return "", msg.New(msg.Invalid, "mode", "unknown mode %q; available: patch, remove, write", mode)
		},
	})
}
