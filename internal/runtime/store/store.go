package historyStore

import (
	"database/sql"
	_ "embed"
	"errors"
	"log/slog"

	"github.com/pardnchiu/go-pkg/utils/msg"
	go_sqlkit_core "github.com/pardnchiu/go-sqlkit/core"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
)

//go:embed migrate.sql
var migrateSQL string

var conn *go_sqlkit_core.Connector

func New() error {
	c := filesystem.DB()
	if c == nil {
		return msg.New(msg.Internal, "internal/filesystem", "OpenDB has not run")
	}
	if err := addSessionRole(c); err != nil {
		return err
	}
	if _, err := addColumn(c, "messages", "path"); err != nil {
		return err
	}
	if _, err := c.Exec(migrateSQL); err != nil {
		return msg.Wrap(msg.Internal, "sql: DB.Exec", "[migrate]", err)
	}

	conn = c
	return nil
}

func addSessionRole(c *go_sqlkit_core.Connector) error {
	added, err := addColumn(c, "session", "role")
	if err != nil || !added {
		return err
	}
	if _, err := c.Exec(`UPDATE session SET role = rule WHERE role = '' AND rule <> ''`); err != nil {
		return msg.Wrap(msg.Internal, "sql: DB.Exec", "[UPDATE session SET role]", err)
	}
	return nil
}

func addColumn(c *go_sqlkit_core.Connector, table, column string) (bool, error) {
	pragma := "[PRAGMA table_info " + table + "]"
	rows, err := c.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return false, msg.Wrap(msg.Internal, "sql: DB.Query", pragma, err)
	}
	defer rows.Close()

	var columns, found int
	for rows.Next() {
		var (
			cid, notNull, pk int
			name, dataType   string
			defaultValue     any
		)
		if err := rows.Scan(&cid, &name, &dataType, &notNull, &defaultValue, &pk); err != nil {
			return false, msg.Wrap(msg.Internal, "sql: Rows.Scan", pragma, err)
		}
		columns++
		if name == column {
			found++
		}
	}
	if err := rows.Err(); err != nil {
		return false, msg.Wrap(msg.Internal, "sql: Rows.Err", pragma, err)
	}
	if columns == 0 || found > 0 {
		return false, nil
	}

	if _, err := c.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + column + ` TEXT NOT NULL DEFAULT ''`); err != nil {
		return false, msg.Wrap(msg.Internal, "sql: DB.Exec", "[ALTER TABLE "+table+" ADD COLUMN "+column+"]", err)
	}
	return true, nil
}

func Close() {
	conn = nil
}

func IsReady() bool {
	return conn != nil
}

func IsExist(sessionID string) bool {
	if conn == nil {
		return false
	}

	var exists bool
	if err := conn.Read.QueryRow(`
	SELECT EXISTS(SELECT 1 FROM messages WHERE session_id = ?)
	`, sessionID).Scan(&exists); err != nil && !errors.Is(err, sql.ErrNoRows) {
		slog.Warn("sql: Row.Scan",
			slog.String("session", sessionID),
			slog.String("error", err.Error()))
	}
	return exists
}

func SetStartAt(sessionID string, timestamp int64) error {
	if conn == nil {
		return nil
	}

	_, err := conn.Exec(`
	INSERT INTO message_meta (session_id, start_at)
	VALUES (?, ?)
	ON CONFLICT(session_id)
	DO UPDATE SET start_at = excluded.start_at
	`, sessionID, timestamp)
	return err
}

func GetStartAt(sessionID string) int64 {
	if conn == nil {
		return 0
	}

	var ts int64
	if err := conn.Read.QueryRow(`
	SELECT start_at
	FROM message_meta
	WHERE session_id = ?
	`, sessionID).Scan(&ts); err != nil && !errors.Is(err, sql.ErrNoRows) {
		slog.Warn("sql: Row.Scan",
			slog.String("session", sessionID),
			slog.String("error", err.Error()))
	}
	return ts
}
