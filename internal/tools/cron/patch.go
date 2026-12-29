package cron

import (
	"fmt"
	"strings"
	"time"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/filesystem/skill"
	"github.com/pardnchiu/agenvoy/internal/runtime"
)

func patchSchedule(target, when, path, name string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return patchTime(target, when, name)
	}
	count, err := countEntries(target, name)
	if err != nil {
		return "", err
	}
	if count == 0 {
		return fmt.Sprintf("no %s found for skill %q", target, name), nil
	}
	dir, err := skill.ResolveSchedulePath(path)
	if err != nil {
		return "", err
	}
	done := fmt.Sprintf("patched %s for skill %q", target, name)
	if strings.TrimSpace(when) != "" {
		if done, err = patchTime(target, when, name); err != nil {
			return "", err
		}
	}
	return bindPath(done, name, dir)
}

func patchTime(target, when, skill string) (string, error) {
	switch target {
	case "task":
		at, err := ParseTime(when)
		if err != nil {
			return "", err
		}
		if !at.After(time.Now()) {
			return "", msg.New(msg.Invalid, "time", "already gone: %s", at.Local().Format("2006-01-02 15:04:05"))
		}
		patched, err := runtime.PatchTask(skill, at.UTC())
		if err != nil {
			return "", err
		}
		if patched == 0 {
			return fmt.Sprintf("no task found for skill %q", skill), nil
		}
		return fmt.Sprintf("patched %d task(s) for skill %q; new fire time: %s",
			patched, skill, at.Local().Format("2006-01-02 15:04:05")), nil

	case "cron":
		expression := strings.TrimSpace(when)
		if err := ValidateCron(expression); err != nil {
			return "", err
		}
		patched, err := runtime.PatchCron(skill, expression)
		if err != nil {
			return "", err
		}
		if patched == 0 {
			return fmt.Sprintf("no cron found for skill %q", skill), nil
		}
		return fmt.Sprintf("patched %d cron(s) for skill %q; new expression: %s",
			patched, skill, expression), nil
	}
	return "", msg.New(msg.Invalid, "target", "must be 'task' or 'cron' (got %q)", target)
}
