package history

import (
	"encoding/json"
	"log/slog"
	"sync"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	historystore "github.com/pardnchiu/agenvoy/internal/runtime/store"
)

var muMap sync.Map

func Append(sessionID string, delta []Record) error {
	if sessionID == "" || len(delta) == 0 {
		return nil
	}

	mu, _ := muMap.LoadOrStore(sessionID, &sync.Mutex{})
	lock := mu.(*sync.Mutex)
	lock.Lock()
	defer lock.Unlock()

	historyPath := filesystem.HistoryPath(sessionID)

	latest, err := go_pkg_filesystem.ReadJSON[[]Record](historyPath)
	if err != nil {
		latest = nil
	}
	latest = normalize(latest)
	latest = append(latest, delta...)

	raw, err := json.Marshal(latest)
	if err != nil {
		return msg.Wrap(msg.Internal, "json: Marshal", "", err)
	}
	if err := go_pkg_filesystem.WriteFile(historyPath, string(raw), 0644); err != nil {
		return msg.Wrap(msg.Internal, "go_pkg_filesystem: WriteFile", historyPath, err)
	}

	if historystore.IsReady() && !historystore.IsExist(sessionID) && len(latest) > len(delta) {
		if err := historystore.Write(sessionID, rows(latest)); err != nil {
			slog.Warn("historyStore Write",
				slog.String("session", sessionID),
				slog.String("error", err.Error()))
		}
	} else {
		if err := historystore.Write(sessionID, rows(delta)); err != nil {
			slog.Warn("historyStore Write",
				slog.String("session", sessionID),
				slog.String("error", err.Error()))
		}
	}

	if len(raw) > configs.MAX_HISTORY_BYTES {
		compact(sessionID, historyPath, latest, len(raw))
	}

	return nil
}

func ClearMutex(sessionID string) {
	muMap.Delete(sessionID)
}

func Get(sessionID string) (old, max []Record) {
	historyPath := filesystem.HistoryPath(sessionID)
	oldHistory, err := go_pkg_filesystem.ReadJSON[[]Record](historyPath)
	if err != nil {
		return nil, nil
	}
	oldHistory = normalize(oldHistory)

	maxHistory := oldHistory
	if len(oldHistory) > configs.MAX_HISTORY_MESSAGES {
		maxHistory = oldHistory[len(oldHistory)-configs.MAX_HISTORY_MESSAGES:]
	}
	return oldHistory, maxHistory
}
