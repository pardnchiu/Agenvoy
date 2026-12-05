package memory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/runtime/torii"
)

var ErrRecordNotFound = errors.New("record not found")

type Record struct {
	ID        string   `json:"id"`
	Timestamp int64    `json:"timestamp"`
	ToolName  string   `json:"tool_name"`
	Keywords  []string `json:"keywords"`
	Symptom   string   `json:"symptom"`
	Cause     string   `json:"cause,omitempty"`
	Action    string   `json:"action"`
	Outcome   string   `json:"outcome,omitempty"`
}

func Save(ctx context.Context, sessionID string, record Record) (string, error) {
	if record.Outcome != "resolved" {
		return "discarded", nil
	}

	record.Keywords = getKeywords(record.Keywords)
	errType := getMessage(record.Symptom + "\n" + record.Cause)
	if errType != "unknown" {
		record.Keywords = getKeywords(append(record.Keywords, "error_type:"+errType))
	}

	now := time.Now()
	h := sha256.Sum256([]byte(record.ToolName + strconv.FormatInt(now.UnixNano(), 10)))
	record.ID = hex.EncodeToString(h[:])
	record.Timestamp = now.Unix()

	raw, err := json.Marshal(record)
	if err != nil {
		return "", msg.Wrap(msg.Internal, "json: Marshal", "", err)
	}

	key := fmt.Sprintf("%s:%d", record.ToolName, now.UnixNano())
	db := torii.DB(torii.DBErrorMemory)
	value := string(raw)
	expireAt := torii.TTL(configs.TTL_MEMORY_SEC)

	if err := db.SetVector(ctx, key, value, expireAt); err != nil {
		return "", msg.Wrap(msg.Internal, "runtime/torii: Session.SetVector", "", err)
	}

	return fmt.Sprintf("Remember the Error: %s", record.ID), nil
}

func UpdateAction(ctx context.Context, id, action string) (*Record, error) {
	id = strings.TrimSpace(id)
	action = strings.TrimSpace(action)
	if id == "" {
		return nil, msg.New(msg.Invalid, "id", "required")
	}
	if action == "" {
		return nil, msg.New(msg.Invalid, "action", "required")
	}

	db := torii.DB(torii.DBErrorMemory)
	for _, entry := range db.Scan(ctx, "*", torii.ScanOption{Contains: id}) {
		var record Record
		if err := json.Unmarshal([]byte(entry.Value()), &record); err != nil {
			continue
		}
		if record.ID != id {
			continue
		}
		if record.Action == action {
			return &record, nil
		}

		record.Action = action
		raw, err := json.Marshal(record)
		if err != nil {
			return nil, msg.Wrap(msg.Internal, "json: Marshal", "", err)
		}
		if err := db.SetVector(ctx, entry.Key, string(raw), torii.TTL(configs.TTL_MEMORY_SEC)); err != nil {
			return nil, msg.Wrap(msg.Internal, "runtime/torii: Session.SetVector", "", err)
		}
		return &record, nil
	}
	return nil, ErrRecordNotFound
}

func getKeywords(keywords []string) []string {
	if len(keywords) == 0 {
		return nil
	}

	seen := make(map[string]struct{}, len(keywords))
	result := make([]string, 0, len(keywords))
	for _, keyword := range keywords {
		str := strings.TrimSpace(strings.ToLower(keyword))
		if str == "" {
			continue
		}
		if _, ok := seen[str]; ok {
			continue
		}
		seen[str] = struct{}{}
		result = append(result, str)
	}
	return result
}

func getMessage(str string) string {
	str = strings.ToLower(strings.TrimSpace(str))
	switch {
	case str == "":
		return "unknown"
	case strings.Contains(str, "not exist:"),
		strings.Contains(str, "tool not found"),
		strings.Contains(str, "unsupported tool"):
		return "tool_not_exist"
	case strings.Contains(str, "required"):
		return "required_param"
	case strings.Contains(str, "invalid"):
		return "invalid_param"
	case strings.Contains(str, "timeout"),
		strings.Contains(str, "deadline exceeded"):
		return "timeout"
	case strings.Contains(str, "unauthorized"),
		strings.Contains(str, "forbidden"),
		strings.Contains(str, "permission denied"),
		strings.Contains(str, "access denied"):
		return "permission"
	case strings.Contains(str, "no result"),
		strings.Contains(str, "no data"),
		strings.Contains(str, "not found"),
		strings.Contains(str, "empty result"):
		return "no_result"
	default:
		return "other"
	}
}
