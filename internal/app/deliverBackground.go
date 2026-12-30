package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/pardnchiu/agenvoy/internal/agents/exec"
	"github.com/pardnchiu/agenvoy/internal/agents/exec/subagent"
	agentstypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/tools/interactive"
)

func DeliverBackground(sessionID, jobID, id, result string) {
	parentTask, err := interactive.FinishBackground(sessionID, jobID, id, result)
	if err != nil {
		if errors.Is(err, interactive.ErrBackgroundCanceled) {
			return
		}
		slog.Warn("interactive.FinishBackground",
			slog.String("session", sessionID),
			slog.String("job", jobID),
			slog.String("error", err.Error()))
		return
	}
	interactive.SettleBackground(sessionID, parentTask)
}

func DeliverBackgroundUpdate(sessionID, jobID, id, text string) {
	if _, err := interactive.UpdateBackground(sessionID, jobID, id, text); err != nil {
		slog.Warn("interactive.UpdateBackground",
			slog.String("session", sessionID),
			slog.String("job", jobID),
			slog.String("error", err.Error()))
	}
}

func backgroundContext(job interactive.BackgroundJob) context.Context {
	return agentstypes.WithWindowHash(agentstypes.WithOrigin(context.Background(), job.Origin), job.WindowHash)
}

func RunBackgroundJob(job interactive.BackgroundJob) {
	go func() {
		defer interactive.CloseBackgroundJob(job.SessionID, job.ID)
		logs := make([]io.Writer, 0, len(job.Legs))
		for _, leg := range job.Legs {
			path := filesystem.BackgroundLogPath(job.SessionID, leg.ID)
			file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
			if err != nil {
				slog.Warn("os.OpenFile",
					slog.String("path", path),
					slog.String("error", err.Error()))
				continue
			}
			defer file.Close()
			logs = append(logs, file)
		}
		bgLog := io.MultiWriter(logs...)
		fmt.Fprintf(bgLog, "%s follow-up: started\n", time.Now().Format("15:04:05"))

		input := interactive.BackgroundJobInput(job)
		ctx := backgroundContext(job)
		data := exec.Prepare(exec.ExecuteMeta{
			WorkDir:       job.WorkDir,
			InputNoRecord: input,
			Input:         input,
			SessionID:     job.SessionID,
			Mode:          job.Mode,
			TUI:           job.Origin == "cli-",
		})
		events, wait := exec.Stream(ctx, job.SessionID, 64, func(stream chan<- agentstypes.Event) error {
			return exec.Run(ctx, data, stream, false)
		})
		for ev := range events {
			subagent.WriteBackgroundLog(bgLog, ev)
		}
		if err := wait(); err != nil {
			slog.Warn("exec.Run",
				slog.String("session", job.SessionID),
				slog.String("job", job.ID),
				slog.String("error", err.Error()))
		}
	}()
}
