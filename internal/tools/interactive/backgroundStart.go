package interactive

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strings"

	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"
	"github.com/pardnchiu/go-pkg/utils/msg"

	agenttypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
)

type BackgroundDeliver func(sessionID, jobID, id, result string)

var (
	backgroundDeliver BackgroundDeliver
	backgroundUpdate  BackgroundDeliver
	backgroundTrigger func(job BackgroundJob)
)

func SetBackgroundDeliver(deliver, update BackgroundDeliver, trigger func(job BackgroundJob)) {
	backgroundDeliver = deliver
	backgroundUpdate = update
	backgroundTrigger = trigger
}

func BackgroundGoalProperties() map[string]any {
	return map[string]any{
		"objective": map[string]any{
			"type":        "string",
			"description": "Pairs with background=true: standalone goal for the background group (after this task ends, the follow-up sees only objective, next, leg reports, and this task's id). Same-turn legs share one group; first non-empty wins.",
		},
		"next": map[string]any{
			"type":        "string",
			"description": "Pairs with background=true: action once all group legs finish after this task ends, e.g. 'compare the three reports and push a summary to telegram' (while open, each report arrives here instead).",
		},
	}
}

func BackgroundAllowed(ctx context.Context) bool {
	return agenttypes.OriginFrom(ctx) == "cli-" && agenttypes.DeliverToFrom(ctx) == ""
}

func StartBackground(ctx context.Context, sessionID, taskHash, group, workDir string, goal BackgroundGoal, prefix, description string, run func(ctx context.Context, report func(string), log io.Writer) string) (string, error) {
	if taskHash == "" || backgroundDeliver == nil {
		return "", msg.New(msg.Unavailable, "background", "this request has no session task to resume; run it without background")
	}
	if err := AcquireBackgroundSlot(sessionID); err != nil {
		return "", err
	}

	id := prefix + "_" + strings.ReplaceAll(go_pkg_utils.UUID(), "-", "")[:8]
	logDir := filesystem.BackgroundDir(sessionID)
	if err := os.MkdirAll(logDir, 0o700); err != nil {
		ReleaseBackgroundSlot(sessionID)
		return "", msg.Wrap(msg.Internal, "os: MkdirAll", logDir, err)
	}
	logPath := filesystem.BackgroundLogPath(sessionID, id)
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC|os.O_APPEND, 0o600)
	if err != nil {
		ReleaseBackgroundSlot(sessionID)
		return "", msg.Wrap(msg.Internal, "os: OpenFile", logPath, err)
	}
	removeLog := func() {
		_ = logFile.Close()
		_ = os.Remove(logPath)
	}
	jobID, err := addLeg(sessionID, taskHash, group, workDir, agenttypes.WindowHash(ctx), goal, id, description)
	if err != nil {
		removeLog()
		ReleaseBackgroundSlot(sessionID)
		return "", err
	}

	bgCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	RegisterBackgroundCancel(sessionID, taskHash, id, cancel)
	go func() {
		defer ReleaseBackgroundSlot(sessionID)
		defer cancel()
		defer logFile.Close()
		result := "failed: background task ended without a result"
		defer func() {
			if r := recover(); r != nil {
				slog.Error(msg.Text(msg.Internal, "background task: panic recovered"),
					slog.String("session", sessionID),
					slog.String("id", id),
					slog.Any("panic", r))
				result = fmt.Sprintf("failed: panic: %v", r)
			}
			backgroundDeliver(sessionID, jobID, id, result)
		}()
		result = run(bgCtx, func(text string) {
			if backgroundUpdate != nil && bgCtx.Err() == nil {
				backgroundUpdate(sessionID, jobID, id, text)
			}
		}, logFile)
	}()
	return id, nil
}
