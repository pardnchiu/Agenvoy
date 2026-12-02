package file

import (
	"os"
	"time"

	"github.com/pardnchiu/go-pkg/utils/msg"

	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func requireFresh(e *tooltypes.Executor, absPath string, modTime time.Time) error {
	readAt, ok := e.ReadModTime(absPath)
	if !ok {
		return msg.New(msg.Conflict, "file", "%s has not been read in this turn; read_files it first and build the edit from its current bytes. Nothing was written", absPath)
	}
	if !modTime.Equal(readAt) {
		return msg.New(msg.Conflict, "file", "%s changed on disk after it was read (modified %s, read version %s), by the user, a formatter or another command; read_files it again before editing. Nothing was written",
			absPath, modTime.Format(time.RFC3339Nano), readAt.Format(time.RFC3339Nano))
	}
	return nil
}

func markWritten(e *tooltypes.Executor, absPath string) {
	if info, err := os.Stat(absPath); err == nil {
		e.MarkRead(absPath, info.ModTime())
	}
}
