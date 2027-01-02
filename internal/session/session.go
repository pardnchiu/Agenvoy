package session

import (
	"context"
	"log/slog"
	"strings"

	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	historystore "github.com/pardnchiu/agenvoy/internal/runtime/store"
	configbot "github.com/pardnchiu/agenvoy/internal/session/config/bot"
	"github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
)

type NamedSession struct {
	SessionID string
	SelfID    string
	Name      string
	Role      string
}

func New(prefix string) (string, error) {
	uuid := go_pkg_utils.UUID()
	if uuid == "" {
		return "", msg.New(msg.Internal, "go_pkg_utils: UUID", "no UUID generated")
	}

	sessionID := prefix + uuid
	if err := configbot.Save(sessionID, "", "", false); err != nil {
		slog.Debug("configBot Save",
			slog.String("session", sessionID),
			slog.String("error", err.Error()))
	}
	return sessionID, nil
}

func FindTemp() string {
	dirs, err := go_pkg_filesystem_reader.ListDirs(filesystem.SessionsDir)
	if err != nil {
		return ""
	}
	for _, dir := range dirs {
		sid := dir.Name
		if !strings.HasPrefix(sid, "temp-") {
			continue
		}
		if ClaimIdle(sid) {
			return sid
		}
	}
	return ""
}

func AcquireTemp() (string, error) {
	if idleID := FindTemp(); idleID != "" {
		boundary.Revoke(idleID)
		if model, reasoning := configbot.GetModel(idleID); model != configbot.DefaultModel || reasoning != configbot.DefaultReasoning {
			configbot.SetModel(idleID, configbot.DefaultModel, configbot.DefaultReasoning)
		}
		return idleID, nil
	}
	newID, err := New("temp-")
	if err != nil {
		return "", msg.Trace("create temp session", "", err)
	}
	ClaimIdle(newID)
	return newID, nil
}

func ListSessions() []NamedSession {
	dirs, err := go_pkg_filesystem_reader.ListDirs(filesystem.SessionsDir)
	if err != nil {
		return nil
	}
	var list []NamedSession
	for _, dir := range dirs {
		sid := dir.Name
		if strings.HasPrefix(sid, "temp-") {
			continue
		}
		selfID, name, body := configbot.GetPersona(sid)
		if selfID == "" {
			continue
		}
		list = append(list, NamedSession{
			SessionID: sid,
			SelfID:    selfID,
			Name:      name,
			Role:      strings.TrimSpace(body),
		})
	}
	return list
}

func GetSessionIDBySelfID(selfID string) string {
	if selfID == "" {
		return ""
	}
	sid := historystore.FindSessionBySelfID(context.Background(), selfID)
	if strings.HasPrefix(sid, "temp-") {
		return ""
	}
	return sid
}
