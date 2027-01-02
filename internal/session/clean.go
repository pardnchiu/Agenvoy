package session

import (
	"context"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	historystore "github.com/pardnchiu/agenvoy/internal/runtime/store"
	"github.com/pardnchiu/agenvoy/internal/runtime/torii"
)

func Clean() {
	entries, err := os.ReadDir(filesystem.SessionsDir)
	if err != nil {
		slog.Warn("os ReadDir",
			slog.String("dir", filesystem.SessionsDir),
			slog.String("error", err.Error()))
		return
	}
	now := time.Now()
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if strings.HasPrefix(entry.Name(), "temp-") && ClaimIdle(entry.Name()) {
			cleanTemp(entry.Name(), now)
		}
	}
}

func cleanTemp(sessionID string, now time.Time) {
	defer HoldTemp(sessionID)()

	sessionDir := filesystem.SessionDir(sessionID)
	if now.Sub(latestModTime(sessionDir)) <= 30*time.Minute || !clearSessionRows(sessionID) {
		return
	}
	if err := os.RemoveAll(sessionDir); err != nil {
		slog.Debug("os RemoveAll",
			slog.String("dir", sessionID),
			slog.String("error", err.Error()))
	}
}

func latestModTime(dir string) time.Time {
	var latest time.Time
	_ = filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			slog.Debug("DirEntry Info",
				slog.String("entry", d.Name()),
				slog.String("error", err.Error()))
			return nil
		}
		if t := info.ModTime(); t.After(latest) {
			latest = t
		}
		return nil
	})
	return latest
}

func clearSessionRows(sessionID string) bool {
	ctx := context.Background()
	if err := historystore.Clear(sessionID); err != nil {
		slog.Warn("historystore.Clear",
			slog.String("session", sessionID),
			slog.String("error", err.Error()))
		return false
	}
	if err := historystore.DeleteSession(ctx, sessionID); err != nil {
		slog.Warn("historystore.DeleteSession",
			slog.String("session", sessionID),
			slog.String("error", err.Error()))
		return false
	}

	db := torii.DB(torii.DBSessionHist)
	if keys := db.Keys(ctx, sessionID+":*"); len(keys) > 0 {
		db.Del(ctx, keys...)
	}
	return true
}
