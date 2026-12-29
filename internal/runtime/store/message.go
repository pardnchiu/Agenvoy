package historyStore

import (
	"fmt"
	"strings"

	go_llm_router "github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-pkg/utils/msg"
)

type Message struct {
	SendAt  int64
	Role    string
	Content string
	Sender  string
	Path    string
}

func Write(sessionID string, list []Message) error {
	if conn == nil || len(list) == 0 {
		return nil
	}

	tx, err := conn.Write.Begin()
	if err != nil {
		return msg.Wrap(msg.Internal, "sql: Tx.Begin", "", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
	INSERT INTO messages (session_id, send_at, role, content, sender, path)
	VALUES (?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return msg.Wrap(msg.Internal, "sql: Tx.Prepare", "[INSERT messages]", err)
	}
	defer stmt.Close()

	var lastTS int64
	for _, row := range list {
		if strings.TrimSpace(row.Content) == "" {
			continue
		}

		ts := row.SendAt
		if ts == 0 && lastTS > 0 {
			ts = lastTS + 1
		}
		if ts > lastTS {
			lastTS = ts
		}

		if _, err := stmt.Exec(sessionID, ts, row.Role, row.Content, row.Sender, row.Path); err != nil {
			return msg.Wrap(msg.Internal, "sql: Stmt.Exec", "", err)
		}
	}

	return tx.Commit()
}

func ExtractContent(content any) string {
	switch val := content.(type) {
	case string:
		return val

	case []go_llm_router.ContentPart:
		var parts []string
		for _, part := range val {
			if part.Type == "text" && part.Text != "" {
				parts = append(parts, part.Text)
			}
		}
		return strings.Join(parts, "\n")

	case []any:
		var parts []string
		for _, item := range val {
			dic, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if text, _ := dic["type"].(string); text == "text" {
				if text, _ := dic["text"].(string); text != "" {
					parts = append(parts, text)
				}
			}
		}
		return strings.Join(parts, "\n")

	default:
		if content == nil {
			return ""
		}
		return fmt.Sprint(content)
	}
}

func Clear(sessionID string) error {
	if conn == nil {
		return nil
	}

	if _, err := conn.Exec(`
	DELETE FROM messages
	WHERE session_id = ?
	`, sessionID); err != nil {
		return msg.Wrap(msg.Internal, "sql: DB.Exec", "[DELETE messages]", err)
	}

	if _, err := conn.Exec(`
	DELETE FROM message_meta
	WHERE session_id = ?
	`, sessionID); err != nil {
		return msg.Wrap(msg.Internal, "sql: DB.Exec", "[DELETE message_meta]", err)
	}
	return nil
}
