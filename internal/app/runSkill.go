package app

import (
	"context"
	"log/slog"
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
	sessionID, err := filesystem.ResolveSessionID(sessionID)
	if err != nil {
		return err
	}
	body, err := skill.GetSchedule(skillName)
	if err != nil {
		return msg.Trace("filesystem/skill: GetSchedule", skillName, err)
	}
	path, err := skill.ReadSchedulePath(skillName)
	if err != nil {
		return err
	}
	workDir, err := skill.ResolveSchedulePath(path)
	if err != nil {
		return msg.Trace("filesystem/skill: ResolveSchedulePath", skillName, err)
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

	execCtx := exec.WithSchedule(exec.WithBotPushPrefix(ctx, skillName))
	mode := agentstypes.MODE_AUTO
	if agentsexecallowskill.Match(agentsexecallowskill.ScheduleName(skillName)) {
		mode = agentstypes.MODE_TRUST
	}
	data := exec.ExecuteMeta{
		WorkDir:       workDir,
		SessionID:     sessionID,
		IgnoreHistory: strings.HasPrefix(sessionID, "temp-"),
		InputNoRecord: body,
		Input:         body,
		ExcludeTools:  append(append([]string{}, scheduleExcludeTools...), tools.TUIOnlyTools...),
		ExcludeSkills: tools.TUIOnlySkills,
		Mode:          mode,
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
