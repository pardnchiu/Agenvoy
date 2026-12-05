package session

import (
	"context"
	"os"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	runtimestore "github.com/pardnchiu/agenvoy/internal/runtime/store"
	"github.com/pardnchiu/agenvoy/internal/runtime/torii"
	sessionhistory "github.com/pardnchiu/agenvoy/internal/session/history"
)

func Reset(sessionID string, withSummary bool) (int, error) {
	if sessionID == "" {
		return 0, msg.New(msg.Invalid, "session id", "required")
	}
	if err := os.Remove(filesystem.HistoryPath(sessionID)); err != nil && !os.IsNotExist(err) {
		return 0, msg.Wrap(msg.Internal, "os: Remove", filesystem.HistoryPath(sessionID), err)
	}

	if err := runtimestore.ClearAction(context.Background(), sessionID); err != nil {
		return 0, msg.Trace("runtime/store: ClearAction", "", err)
	}

	if err := os.RemoveAll(filesystem.PendingDir(sessionID)); err != nil {
		return 0, msg.Wrap(msg.Internal, "os: RemoveAll", filesystem.PendingDir(sessionID), err)
	}

	if err := os.Remove(filesystem.ActionLogPath(sessionID)); err != nil && !os.IsNotExist(err) {
		return 0, msg.Wrap(msg.Internal, "os: Remove", filesystem.ActionLogPath(sessionID), err)
	}

	if err := runtimestore.Clear(sessionID); err != nil {
		return 0, msg.Trace("runtime/store: Clear", "", err)
	}
	sessionhistory.ClearMutex(sessionID)

	if !withSummary {
		if err := os.Remove(filesystem.SummaryPath(sessionID)); err != nil && !os.IsNotExist(err) {
			return 0, msg.Wrap(msg.Internal, "os: Remove", filesystem.SummaryPath(sessionID), err)
		}
		if err := os.Remove(filesystem.SummaryCursorPath(sessionID)); err != nil && !os.IsNotExist(err) {
			return 0, msg.Wrap(msg.Internal, "os: Remove", filesystem.SummaryCursorPath(sessionID), err)
		}
	}

	db := torii.DB(torii.DBSessionHist)
	keys := db.Keys(context.Background(), sessionID+":*")
	if len(keys) == 0 {
		return 0, nil
	}
	return db.Del(context.Background(), keys...), nil
}
