package cron

import (
	"fmt"
	"strings"
	"time"

	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/runtime"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func writeSchedule(e *tooltypes.Executor, target, when, path, skill string) (string, error) {
	if err := filesystem.CheckDirName("skill", skill); err != nil {
		return "", err
	}
	if !go_pkg_filesystem_reader.Exists(filesystem.ScheduleSkillPath(skill)) {
		return "", msg.New(msg.NotFound, "skill", "%q not found under %s. mode=write only binds a skill created by the cron_generate flow; call read_guides(topics=['cron_generate', 'skill_generate']) and follow it. Do not call mode=write with a hand-made name", skill, filesystem.ScheduleSkillPath(skill))
	}

	dir, err := newSchedulePath(e, path, skill)
	if err != nil {
		return "", err
	}

	switch target {
	case "task":
		at, err := ParseTime(when)
		if err != nil {
			return "", err
		}
		if !at.After(time.Now()) {
			return "", msg.New(msg.Invalid, "time", "already gone: %s", at.Local().Format("2006-01-02 15:04:05"))
		}
		entry := runtime.TaskEntry{
			At:        at.UTC(),
			SessionID: strings.TrimSpace(e.SessionID),
			Skill:     skill,
		}
		if err := runtime.AppendTask(entry); err != nil {
			return "", err
		}
		return bindPath(fmt.Sprintf("task scheduled: %s fires at %s",
			skill, at.Local().Format("2006-01-02 15:04:05")), skill, dir)

	case "cron":
		expression := strings.TrimSpace(when)
		if err := ValidateCron(expression); err != nil {
			return "", err
		}
		entry := runtime.CronEntry{
			Expression: expression,
			SessionID:  strings.TrimSpace(e.SessionID),
			Skill:      skill,
		}
		if err := runtime.AppendCron(entry); err != nil {
			return "", err
		}
		return bindPath(fmt.Sprintf("cron scheduled: %s for %s", expression, skill), skill, dir)
	}
	return "", msg.New(msg.Invalid, "target", "must be 'task' or 'cron' (got %q)", target)
}
