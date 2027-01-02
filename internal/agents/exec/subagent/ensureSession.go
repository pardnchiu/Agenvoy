package subagent

import (
	"strings"

	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/session"
)

func ensureSession(sessionID string) (string, error) {
	sessID := strings.TrimSpace(sessionID)
	if sessID != "" && go_pkg_filesystem_reader.IsDir(filesystem.SessionDir(sessID)) {
		return sessID, nil
	}

	return session.AcquireTemp()
}
