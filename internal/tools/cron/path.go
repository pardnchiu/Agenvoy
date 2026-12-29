package cron

import (
	"fmt"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/filesystem/skill"
	"github.com/pardnchiu/agenvoy/internal/runtime"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func newSchedulePath(e *tooltypes.Executor, path, name string) (string, error) {
	if strings.TrimSpace(path) == "" {
		current, err := skill.ReadSchedulePath(name)
		if err != nil {
			return "", err
		}
		path = current
	}
	if path == "" {
		path = e.WorkDir
	}
	return skill.ResolveSchedulePath(path)
}

func bindPath(done, name, dir string) (string, error) {
	revoked, err := skill.WriteSchedulePath(name, dir)
	if err != nil {
		return "", msg.Trace(done+", but its path was not saved", name, err)
	}
	done += fmt.Sprintf("; runs in %s", dir)
	if revoked {
		done += "\ntrust was revoked because the path changed; tell the user to trust it again in /schedule → permission (or WebUI Schedule → Setting schedule)"
	}
	return done, nil
}

func shownPath(name string) string {
	path, err := skill.ReadSchedulePath(name)
	if err != nil {
		return ""
	}
	if path == "" {
		return "~"
	}
	return path
}

func countEntries(target, name string) (int, error) {
	count := 0
	if target == "task" {
		tasks, err := runtime.LoadTasks()
		if err != nil {
			return 0, msg.Wrap(msg.Internal, "runtime: LoadTasks", "", err)
		}
		for _, one := range tasks {
			if one.Skill == name {
				count++
			}
		}
		return count, nil
	}
	crons, err := runtime.LoadCrons()
	if err != nil {
		return 0, msg.Wrap(msg.Internal, "runtime: LoadCrons", "", err)
	}
	for _, one := range crons {
		if one.Skill == name {
			count++
		}
	}
	return count, nil
}
