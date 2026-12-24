package chatbot

import (
	"html"
	"log/slog"
	"strings"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
	"github.com/pardnchiu/agenvoy/internal/utils"
)

func ExtractFiles(ch Channel, sessionID, str string) (string, []string) {
	text, list := utils.ExtractFileMarkers(str)
	paths := make([]string, 0, len(list))
	for _, one := range list {
		path, err := boundary.ResolveRead(sessionID, filesystem.HomeDir, one)
		if err != nil {
			slog.Warn("[Denied] chatbot file: not sent",
				slog.String("session", sessionID),
				slog.String("path", one),
				slog.String("error", err.Error()))
			notice := "⚠️ file not sent, reading it is not allowed: " + one
			if ch == Telegram {
				notice = html.EscapeString(notice)
			}
			text = strings.TrimSpace(text + "\n" + wrapBlock(ch, notice))
			continue
		}
		paths = append(paths, path)
	}
	return text, paths
}
