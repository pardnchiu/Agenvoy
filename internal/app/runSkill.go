package app

import (
	"context"
	"log/slog"
	"os"
	"strings"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/agents/exec"
	agentsexecallowskill "github.com/pardnchiu/agenvoy/internal/agents/exec/allow/skill"
	agentstypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/filesystem/skill"
	configbot "github.com/pardnchiu/agenvoy/internal/session/config/bot"
	"github.com/pardnchiu/agenvoy/internal/tools"
)

var scheduleExcludeTools = []string{
	"write_tool",
	"test_script",
	"write_skill",
	"write_hook",
	"write_mcp",
	"write_schedule",
	"store_secret",
}

func RunSkill(ctx context.Context, sessionID, skillName string) error {
	if err := filesystem.CheckDirName("session_id", sessionID); err != nil {
		return err
	}
	body, err := skill.GetSchedule(skillName)
	if err != nil {
		return msg.Trace("filesystem/skill: GetSchedule", skillName, err)
	}
	sessionDir := filesystem.SessionDir(sessionID)
	if err := go_pkg_filesystem.CheckDir(sessionDir, true); err != nil {
		return err
	}
	if err := configbot.Save(sessionID, "", "", false); err != nil {
		slog.Debug("sessionBot Save",
			slog.String("session", sessionID),
			slog.String("error", err.Error()))
	}

	workDir, err := os.Getwd()
	if err != nil {
		if workDir, err = os.UserHomeDir(); err != nil {
			return msg.New(msg.Internal, "work directory", "cwd and home are both unreadable")
		}
	}

	execCtx := exec.WithSchedule(exec.WithBotPushPrefix(ctx, skillName))
	data := exec.ExecuteMeta{
		WorkDir:       workDir,
		SessionID:     sessionID,
		IgnoreHistory: strings.HasPrefix(sessionID, "temp-"),
		InputNoRecord: body,
		Input:         body,
		ExcludeTools:  append(append([]string{}, scheduleExcludeTools...), tools.TUIOnlyTools...),
		ExcludeSkills: tools.TUIOnlySkills,
		AllowAll:      true,
		Trust:         agentsexecallowskill.Match(agentsexecallowskill.ScheduleName(skillName)),
	}
	events, wait := exec.Stream(execCtx, sessionID, 64, func(stream chan<- agentstypes.Event) (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = msg.New(msg.Internal, "schedule "+skillName, "panic: %v", r)
			}
		}()
		return exec.Run(execCtx, data, stream, false)
	})
	for range events {
	}
	return wait()
}
