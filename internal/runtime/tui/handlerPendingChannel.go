package tui

import (
	"log/slog"

	"github.com/pardnchiu/agenvoy/internal/runtime"
)

type Pending struct {
	id           string
	request      runtime.Request
	needPassword bool
}

func resolvePending(id string, reply runtime.Reply) {
	resolvePendingWithPassword(id, reply, "")
}

func resolvePendingWithPassword(id string, reply runtime.Reply, password string) {
	if err := ipcClient.Load().Reply(id, reply, password); err != nil {
		slog.Warn("ipc.Client.Reply",
			slog.String("id", id),
			slog.String("error", err.Error()))
	}
}
