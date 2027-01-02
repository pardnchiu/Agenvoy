package sessionLog

import (
	"os"
	"time"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
)

func LastActiveAt(sessionID string) time.Time {
	if info, err := os.Stat(filesystem.ActionLogPath(sessionID)); err == nil {
		return info.ModTime()
	}
	if info, err := os.Stat(filesystem.SessionDir(sessionID)); err == nil {
		return info.ModTime()
	}
	return time.Time{}
}
