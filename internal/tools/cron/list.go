package cron

import (
	"encoding/json"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/runtime"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func listSchedule(e *tooltypes.Executor, target string) (string, error) {
	sid := ""
	if e != nil {
		sid = strings.TrimSpace(e.SessionID)
	}

	type taskItem struct {
		runtime.TaskEntry
		Path string `json:"path"`
	}
	type cronItem struct {
		runtime.CronEntry
		Path string `json:"path"`
	}
	type result struct {
		Tasks []taskItem `json:"tasks,omitempty"`
		Crons []cronItem `json:"crons,omitempty"`
	}
	var r result

	if target == "task" || target == "all" {
		tasks, err := runtime.LoadTasks()
		if err != nil {
			return "", msg.Wrap(msg.Internal, "runtime: LoadTasks", "", err)
		}
		for _, t := range tasks {
			if strings.TrimSpace(t.SessionID) == sid {
				r.Tasks = append(r.Tasks, taskItem{t, shownPath(t.Skill)})
			}
		}
	}

	if target == "cron" || target == "all" {
		crons, err := runtime.LoadCrons()
		if err != nil {
			return "", msg.Wrap(msg.Internal, "runtime: LoadCrons", "", err)
		}
		for _, c := range crons {
			if strings.TrimSpace(c.SessionID) == sid {
				r.Crons = append(r.Crons, cronItem{c, shownPath(c.Skill)})
			}
		}
	}

	if len(r.Tasks) == 0 && len(r.Crons) == 0 {
		return "{}", nil
	}

	raw, err := json.Marshal(r)
	if err != nil {
		return "", msg.Wrap(msg.Internal, "json: Marshal", "", err)
	}
	return string(raw), nil
}
