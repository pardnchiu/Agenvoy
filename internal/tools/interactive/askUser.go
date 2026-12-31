package interactive

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/agents"
	agenttypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/runtime"
	"github.com/pardnchiu/agenvoy/internal/runtime/pubsub"
	historystore "github.com/pardnchiu/agenvoy/internal/runtime/store"
	configbot "github.com/pardnchiu/agenvoy/internal/session/config/bot"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

type askQuestion struct {
	Question    string   `json:"question"`
	Detail      string   `json:"detail,omitempty"`
	Options     []string `json:"options,omitempty"`
	MultiSelect bool     `json:"multi_select,omitempty"`
	Secret      bool     `json:"secret,omitempty"`
}

type askState struct {
	Objective string   `json:"objective"`
	Completed []string `json:"completed"`
	NextSteps []string `json:"next_steps"`
}

type ToolAttempt struct {
	Name string `json:"name"`
	ID   string `json:"id"`
	Args string `json:"args"`
}

type ToolResult struct {
	Name   string `json:"name"`
	ID     string `json:"id"`
	Args   string `json:"args,omitempty"`
	Result string `json:"result"`
}

type answeredQuestion struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

type pendingMeta struct {
	TaskHash     string                `json:"task_hash"`
	SessionID    string                `json:"session_id"`
	DeliverTo    string                `json:"deliver_to,omitempty"`
	MessageID    string                `json:"message_id,omitempty"`
	Model        string                `json:"model,omitempty"`
	Reasoning    string                `json:"reasoning,omitempty"`
	Objective    string                `json:"objective,omitempty"`
	AskObjective string                `json:"ask_objective,omitempty"`
	Completed    []string              `json:"completed,omitempty"`
	NextSteps    []string              `json:"next_steps,omitempty"`
	Questions    []runtime.Question    `json:"questions,omitempty"`
	Answer       []answeredQuestion    `json:"answer,omitempty"`
	ToolAttempts []ToolAttempt         `json:"tool_attempts,omitempty"`
	ToolResults  []ToolResult          `json:"tool_results,omitempty"`
	Todos        []agenttypes.TodoItem `json:"todos,omitempty"`
	Files        []string              `json:"files,omitempty"`
	Reply        string                `json:"reply,omitempty"`
	Mode         int                   `json:"mode,omitempty"`
	AllowTurn    bool                  `json:"allow_turn,omitempty"`
	WindowHash   string                `json:"window_hash,omitempty"`
	WorkDir      string                `json:"work_dir,omitempty"`
}

var pendingMu sync.Mutex

func modelAvailable(name string) bool {
	registry := agents.ModelSet()
	agent, ok := registry.Registry[name]
	return ok && agent != nil
}

func registAskUser() {
	toolregister.Regist(toolregister.Def{
		Name:        "ask_user",
		Timeout:     toolregister.NoToolTimeout,
		AlwaysAllow: true,
		Description: `Asks the user one or more questions; returns answers directly, or on non-blocking channels ends the run so a new turn resumes from state.
Use when target, scope, format, or timing is not fixed by the message, active SKILL.md, or fetchable data (git state, files), e.g. "remind me later", "clean up the project", "write me a report"; and when multiple tools fit. A bare /<skill> is fully specified by its SKILL.md: run without asking.
API keys, tokens, passwords → store_secret.`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"questions": map[string]any{
					"type":        "array",
					"description": "Asked in order.",
					"minItems":    1,
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"question": map[string]any{
								"type":        "string",
								"description": "Short question text, e.g. 'Confirm?'.",
							},
							"detail": map[string]any{
								"type":        "string",
								"description": "Supporting context below the question, e.g. detected items or current values.",
							},
							"options": map[string]any{
								"type":        "array",
								"description": "Fixed choices; omit for free text.",
								"items":       map[string]any{"type": "string"},
							},
							"multi_select": map[string]any{
								"type":        "boolean",
								"description": "Pairs with options: true allows multiple picks, false one.",
								"default":     false,
							},
							"secret": map[string]any{
								"type":        "boolean",
								"description": "Free text only (ignored with options): true masks input; answer still returns to you, so use store_secret for credentials.",
								"default":     false,
							},
						},
						"required": []string{"question"},
					},
				},
				"state": map[string]any{
					"type":        "object",
					"description": "Resume context if the run ends here; objective and next_steps must be non-empty.",
					"properties": map[string]any{
						"objective": map[string]any{
							"type":        "string",
							"description": "User's request, verbatim or paraphrased.",
						},
						"completed": map[string]any{
							"type":        "array",
							"items":       map[string]any{"type": "string"},
							"description": "Completed steps with key results; [] if none.",
						},
						"next_steps": map[string]any{
							"type":        "array",
							"items":       map[string]any{"type": "string"},
							"description": "Steps to run once answers arrive.",
						},
					},
					"required": []string{"objective", "completed", "next_steps"},
				},
			},
			"required": []string{"questions", "state"},
		},
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Questions []askQuestion `json:"questions"`
				State     askState      `json:"state"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
			}
			if len(params.Questions) == 0 {
				return "", msg.New(msg.Invalid, "questions", "ask_user requires at least one question in 'questions'")
			}
			if strings.TrimSpace(params.State.Objective) == "" {
				return "", msg.New(msg.Invalid, "state.objective", "required for task resumption")
			}
			if len(params.State.NextSteps) == 0 {
				return "", msg.New(msg.Invalid, "state.next_steps", "required for task resumption")
			}

			questions := make([]runtime.Question, 0, len(params.Questions))
			for i, q := range params.Questions {
				q.Question = strings.TrimSpace(q.Question)
				if q.Question == "" {
					return "", msg.New(msg.Invalid, "questions", "#%d is empty", i+1)
				}
				questions = append(questions, runtime.Question{
					Question:    q.Question,
					Detail:      strings.TrimSpace(q.Detail),
					Options:     q.Options,
					MultiSelect: q.MultiSelect,
					Secret:      q.Secret,
				})
			}

			if agenttypes.AutoModeFrom(ctx) != agenttypes.AutoModeOff {
				return "No user is available in auto mode, so the question was not asked. Decide with your best judgment, state the assumption you made in the reply, and continue.", nil
			}

			answers, err := AskPrompt(ctx, e.SessionID, questions)
			if err != nil {
				return "", err
			}

			raw, err := json.Marshal(map[string]any{"answers": answers})
			if err != nil {
				return "", msg.Wrap(msg.Internal, "json: Marshal", "", err)
			}
			return string(raw), nil
		},
	})
}

func clampPendingText(text string, limit int) string {
	if len(text) <= limit {
		return text
	}
	head := limit * 3 / 4
	tail := limit - head
	elided := len(text) - head - tail
	return strings.ToValidUTF8(text[:head], "") +
		fmt.Sprintf("\n...[%d bytes elided]...\n", elided) +
		strings.ToValidUTF8(text[len(text)-tail:], "")
}

func readPending(path string) (pendingMeta, error) {
	raw, err := go_pkg_filesystem.ReadText(path)
	if err != nil {
		return pendingMeta{}, msg.Wrap(msg.Internal, "go_pkg_filesystem: ReadText", path, err)
	}
	var meta pendingMeta
	if err := json.NewDecoder(strings.NewReader(raw)).Decode(&meta); err != nil {
		return pendingMeta{}, msg.Wrap(msg.Internal, "json: Decode", path, err)
	}
	return meta, nil
}

func writePending(sessionID, taskHash string, meta *pendingMeta) error {
	dir := filesystem.PendingDir(sessionID)
	if err := go_pkg_filesystem.CheckDir(dir, true); err != nil {
		return msg.Wrap(msg.Internal, "go_pkg_filesystem: CheckDir", dir, err)
	}

	meta.TaskHash = taskHash
	meta.SessionID = sessionID
	for i := range meta.ToolResults {
		meta.ToolResults[i].Args = clampPendingText(meta.ToolResults[i].Args, configs.MAX_PENDING_ARGS_BYTES)
		meta.ToolResults[i].Result = clampPendingText(meta.ToolResults[i].Result, configs.MAX_TOOL_RESULT_BYTES)
	}

	if err := go_pkg_filesystem.WriteJSON(filesystem.PendingMetaPath(sessionID, taskHash), meta, false); err != nil {
		return msg.Wrap(msg.Internal, "go_pkg_filesystem: WriteJSON", "", err)
	}
	return nil
}

func FinalizePending(sessionID, taskHash, reply string) {
	if taskHash == "" {
		return
	}
	pendingMu.Lock()
	defer pendingMu.Unlock()

	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		return
	}
	meta.Reply = reply
	if writeErr := writePending(sessionID, taskHash, &meta); writeErr != nil {
		slog.Debug("FinalizePending",
			slog.String("session", sessionID),
			slog.String("error", writeErr.Error()))
	}
}

func RenamePending(sessionID, oldHash, newHash string) error {
	pendingMu.Lock()
	defer pendingMu.Unlock()

	meta, err := readPending(filesystem.PendingMetaPath(sessionID, oldHash))
	if err != nil {
		return msg.Trace("readPending", oldHash, err)
	}
	if err := writePending(sessionID, newHash, &meta); err != nil {
		return msg.Trace("writePending", newHash, err)
	}
	if err := os.Remove(filesystem.PendingMetaPath(sessionID, oldHash)); err != nil {
		return msg.Wrap(msg.Internal, "os: Remove", oldHash, err)
	}
	return nil
}

func DeletePending(sessionID, taskHash string) {
	if taskHash == "" {
		return
	}
	pendingMu.Lock()
	if err := os.Remove(filesystem.PendingMetaPath(sessionID, taskHash)); err != nil && !os.IsNotExist(err) {
		slog.Warn("os.Remove",
			slog.String("path", filesystem.PendingMetaPath(sessionID, taskHash)),
			slog.String("error", err.Error()))
	}
	pendingMu.Unlock()
	SettleBackground(sessionID, taskHash)
}

const (
	canceledReply = "[Canceled]: canceled by user before it finished"
	PendingFlag   = "[Saved to /pending]:"
)

func CancelPending(sessionID, taskHash string) {
	if taskHash == "" {
		return
	}
	pendingMu.Lock()

	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		pendingMu.Unlock()
		return
	}

	reply := strings.TrimSpace(meta.Reply)
	if rest, failed := strings.CutPrefix(reply, PendingFlag); failed || reply == "" {
		meta.Reply = canceledReply
		if failed {
			meta.Reply += "; last error: " + strings.TrimSpace(rest)
		}
		if writeErr := writePending(sessionID, taskHash, &meta); writeErr != nil {
			slog.Debug("CancelPending",
				slog.String("session", sessionID),
				slog.String("error", writeErr.Error()))
		}
	}
	pendingMu.Unlock()
	CleanupPending(sessionID, taskHash)
}

func CompactPending(sessionID, taskHash string) {
	if taskHash == "" {
		return
	}
	pendingMu.Lock()
	defer pendingMu.Unlock()

	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		return
	}

	for i := range meta.ToolResults {
		meta.ToolResults[i].Args = minify(meta.ToolResults[i].Args)
		meta.ToolResults[i].Result = minify(meta.ToolResults[i].Result)
	}

	if writeErr := writePending(sessionID, taskHash, &meta); writeErr != nil {
		slog.Debug("CompactPending", slog.String("session", sessionID), slog.String("error", writeErr.Error()))
	}
}

func minify(str string) string {
	trimmed := strings.TrimSpace(str)
	if trimmed == "" {
		return ""
	}
	var buf bytes.Buffer
	if json.Compact(&buf, []byte(trimmed)) == nil {
		return buf.String()
	}
	return strings.Join(strings.Fields(trimmed), " ")
}

func CleanupPending(sessionID, taskHash string) {
	if taskHash == "" {
		return
	}
	src := filesystem.PendingMetaPath(sessionID, taskHash)
	defer SettleBackground(sessionID, taskHash)
	CompactPending(sessionID, taskHash)

	if !go_pkg_filesystem_reader.Exists(src) {
		return
	}

	raw, err := go_pkg_filesystem.ReadText(src)
	if err != nil {
		slog.Warn("CleanupPending ReadText",
			slog.String("file", src),
			slog.String("error", err.Error()))
		return
	}

	var row historystore.ActionRecord
	if err := json.Unmarshal([]byte(raw), &row); err != nil {
		slog.Warn("CleanupPending Unmarshal",
			slog.String("file", src),
			slog.String("error", err.Error()))
		return
	}
	row.TaskHash = taskHash
	row.EndAt = time.Now()

	if err := historystore.WriteAction(context.Background(), sessionID, row); err != nil {
		slog.Warn("historystore.WriteAction",
			slog.String("session", sessionID),
			slog.String("task", taskHash),
			slog.String("error", err.Error()))
		return
	}

	if err := os.Remove(src); err != nil && !os.IsNotExist(err) {
		slog.Warn("os.Remove",
			slog.String("path", src),
			slog.String("error", err.Error()))
	}
}

var pendingSkipTool = map[string]bool{"write_todo": true}

func CreateExecPending(sessionID, taskHash, objective, messageID, model, reasoning, workDir string, mode int) string {
	if taskHash == "" {
		taskHash = go_pkg_utils.UUID()
	}
	pendingMu.Lock()
	defer pendingMu.Unlock()

	sessionModel, sessionReasoning := configbot.GetModel(sessionID)
	if strings.TrimSpace(model) == "" {
		model = sessionModel
	}
	if strings.TrimSpace(reasoning) == "" {
		reasoning = sessionReasoning
	}
	if err := writePending(sessionID, taskHash, &pendingMeta{Objective: objective, MessageID: messageID, Model: model, Reasoning: reasoning, Mode: mode, WorkDir: workDir}); err != nil {
		slog.Warn("CreateExecPending", slog.String("session", sessionID), slog.String("error", err.Error()))
	}
	return taskHash
}

func LoadPendingModel(sessionID, taskHash string) (model, reasoning string) {
	if taskHash == "" {
		return "", ""
	}
	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil || !modelAvailable(meta.Model) {
		return "", ""
	}
	return meta.Model, meta.Reasoning
}

func LoadPendingWorkDir(sessionID, taskHash string) string {
	if taskHash == "" {
		return ""
	}
	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		return ""
	}
	return meta.WorkDir
}

func LoadPendingMode(sessionID, taskHash string) int {
	if taskHash == "" {
		return agenttypes.MODE_SAFE
	}
	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		return agenttypes.MODE_SAFE
	}
	return meta.Mode
}

func LoadPendingAllowTurn(sessionID, taskHash string) bool {
	if taskHash == "" {
		return false
	}
	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		return false
	}
	return meta.AllowTurn
}

func SetPendingAllowTurn(sessionID, taskHash string) {
	if sessionID == "" || taskHash == "" {
		return
	}
	pendingMu.Lock()
	defer pendingMu.Unlock()
	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil || meta.AllowTurn {
		return
	}
	meta.AllowTurn = true
	if err := writePending(sessionID, taskHash, &meta); err != nil {
		slog.Warn("SetPendingAllowTurn", slog.String("session", sessionID), slog.String("error", err.Error()))
	}
}

func RaisePendingMode(sessionID, taskHash string, mode int) {
	if sessionID == "" || taskHash == "" {
		return
	}
	pendingMu.Lock()
	defer pendingMu.Unlock()
	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil || mode <= meta.Mode {
		return
	}
	meta.Mode = mode
	if err := writePending(sessionID, taskHash, &meta); err != nil {
		slog.Warn("RaisePendingMode", slog.String("session", sessionID), slog.String("error", err.Error()))
	}
}

func LoadPendingMessageID(sessionID, taskHash string) string {
	if taskHash == "" {
		return ""
	}
	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		return ""
	}
	return meta.MessageID
}

func RecordToolAttempt(sessionID, taskHash string, attempt ToolAttempt) {
	if taskHash == "" {
		return
	}
	pendingMu.Lock()
	defer pendingMu.Unlock()

	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		return
	}
	meta.ToolAttempts = []ToolAttempt{attempt}
	if writeErr := writePending(sessionID, taskHash, &meta); writeErr != nil {
		slog.Debug("RecordToolAttempt", slog.String("session", sessionID), slog.String("error", writeErr.Error()))
	}
}

func AppendToolResult(sessionID, taskHash string, result ToolResult, files []string) {
	if taskHash == "" {
		return
	}
	pendingMu.Lock()
	defer pendingMu.Unlock()

	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		return
	}
	meta.Files = mergeFiles(meta.Files, files)
	if pendingSkipTool[result.Name] {
		meta.ToolAttempts = nil
		if writeErr := writePending(sessionID, taskHash, &meta); writeErr != nil {
			slog.Debug("AppendToolResult", slog.String("session", sessionID), slog.String("error", writeErr.Error()))
		}
		return
	}
	for _, existing := range meta.ToolResults {
		if existing.ID == result.ID {
			if writeErr := writePending(sessionID, taskHash, &meta); writeErr != nil {
				slog.Debug("AppendToolResult", slog.String("session", sessionID), slog.String("error", writeErr.Error()))
			}
			return
		}
	}
	meta.ToolResults = append(meta.ToolResults, result)
	meta.ToolAttempts = nil
	if writeErr := writePending(sessionID, taskHash, &meta); writeErr != nil {
		slog.Debug("AppendToolResult", slog.String("session", sessionID), slog.String("error", writeErr.Error()))
	}
}

func listPendingTasks(sessionID string) []string {
	files, err := go_pkg_filesystem_reader.ListFiles(filesystem.PendingDir(sessionID))
	if err != nil {
		return nil
	}
	var hashes []string
	for _, f := range files {
		if !strings.HasSuffix(f.Name, ".json") {
			continue
		}
		hashes = append(hashes, strings.TrimSuffix(f.Name, ".json"))
	}
	return hashes
}

func mergeFiles(existing, added []string) []string {
	out := slices.Clone(existing)
	for _, one := range added {
		if one != "" && !slices.Contains(out, one) {
			out = append(out, one)
		}
	}
	return out
}

func LoadPendingFiles(sessionID, taskHash string) []string {
	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		return nil
	}
	return meta.Files
}

type PendingInfo struct {
	TaskHash     string
	Objective    string
	HasQuestions bool
	UpdatedAt    time.Time
}

func LoadPendingInfo(sessionID, taskHash string) (PendingInfo, bool) {
	path := filesystem.PendingMetaPath(sessionID, taskHash)
	meta, err := readPending(path)
	if err != nil {
		return PendingInfo{}, false
	}

	info := PendingInfo{
		TaskHash:     taskHash,
		Objective:    meta.Objective,
		HasQuestions: len(meta.Questions) > 0,
	}
	// * os.Stat retained: go-pkg exposes no ModTime accessor
	if stat, err := os.Stat(path); err == nil {
		info.UpdatedAt = stat.ModTime()
	}
	return info, true
}

func LoadPendingQuestions(sessionID, taskHash string) ([]runtime.Question, error) {
	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		return nil, err
	}
	return meta.Questions, nil
}

func LoadPendingAnswers(sessionID, taskHash string) (questions, answers []string) {
	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		return nil, nil
	}
	for _, a := range meta.Answer {
		questions = append(questions, a.Question)
		answers = append(answers, a.Answer)
	}
	return questions, answers
}

func buildResumeAnswer(answer any) string {
	switch v := answer.(type) {
	case string:
		return v
	case []any:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok {
				parts = append(parts, s)
			}
		}
		return strings.Join(parts, ", ")
	default:
		raw, _ := json.Marshal(v)
		return string(raw)
	}
}

func LoadResumeMessage(sessionID, taskHash string, answers []any) (full string, history string, err error) {
	meta, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
	if err != nil {
		return "", "", msg.Trace("readPending", "", err)
	}

	if current, _ := configbot.GetModel(sessionID); meta.Model == current && current != configbot.DefaultModel && !modelAvailable(current) {
		slog.Info(msg.Text(msg.NotFound, "resume model: removed, session default reset to auto"),
			slog.String("session", sessionID),
			slog.String("model", current))
		configbot.SetModel(sessionID, configbot.DefaultModel, "")
	}

	var msg strings.Builder

	finished, running := backgroundToReport(parentLegs(sessionID, taskHash))
	if len(meta.Questions) > 0 {
		msg.WriteString("[Resumed Task — ask_user response received]\n\n")
	} else {
		msg.WriteString("[Resumed Task — interrupted execution recovered]\n\n")
	}

	msg.WriteString("## Objective\n")
	msg.WriteString(meta.Objective)
	msg.WriteString("\n")

	if len(meta.Todos) > 0 {
		msg.WriteString("\n## Task Checklist\n")
		msg.WriteString("Your last recorded plan state. Keep it current via `write_todo` as you resume.\n")
		for _, td := range meta.Todos {
			mark := "[ ]"
			switch td.Status {
			case agenttypes.TodoCompleted:
				mark = "[x]"
			case agenttypes.TodoInProgress:
				mark = "[~]"
			}
			msg.WriteString(fmt.Sprintf("- %s %s\n", mark, td.Content))
		}
	}

	completedIDs := make(map[string]bool, len(meta.ToolResults))
	for _, tr := range meta.ToolResults {
		completedIDs[tr.ID] = true
	}

	if len(meta.ToolResults) > 0 {
		msg.WriteString("\n## Completed Tool Results\n")
		msg.WriteString("Actual output from each tool call completed before this task was interrupted — this is the ground truth referenced above, use it directly instead of re-deriving or guessing. A result or args containing `...[N bytes elided]...` is truncated: when the elided part matters, call the same tool with the same args again instead of filling the gap yourself.\n")
		for _, tr := range meta.ToolResults {
			msg.WriteString(fmt.Sprintf("\n### %s (id=%s)\n", tr.Name, tr.ID))
			if tr.Args != "" {
				msg.WriteString(fmt.Sprintf("args=%s\n", tr.Args))
			}
			msg.WriteString(tr.Result)
			msg.WriteString("\n")
		}
	}

	var interrupted []ToolAttempt
	for _, ta := range meta.ToolAttempts {
		if !completedIDs[ta.ID] {
			interrupted = append(interrupted, ta)
		}
	}
	if len(interrupted) > 0 {
		msg.WriteString("\n## Interrupted Tool Calls\n")
		msg.WriteString("These tools were started but did not complete. Decide whether to retry based on the objective.\n")
		for _, ta := range interrupted {
			msg.WriteString(fmt.Sprintf("- **%s** (id=%s): args=%s\n", ta.Name, ta.ID, ta.Args))
		}
	}

	askObjective := strings.TrimSpace(meta.AskObjective)
	if askObjective != "" || len(meta.Completed) > 0 || len(meta.NextSteps) > 0 || len(meta.Answer) > 0 || len(meta.Questions) > 0 {
		msg.WriteString("\n## Question\n")
		if askObjective != "" {
			msg.WriteString(askObjective)
			msg.WriteString("\n")
		}
		if len(meta.Completed) > 0 {
			msg.WriteString("\n### Completed\n")
			for _, s := range meta.Completed {
				msg.WriteString(fmt.Sprintf("- %s\n", s))
			}
		}
		if len(meta.NextSteps) > 0 {
			msg.WriteString("\n### Remaining Steps\n")
			for _, s := range meta.NextSteps {
				msg.WriteString(fmt.Sprintf("- %s\n", s))
			}
		}
		if len(meta.Answer) > 0 {
			msg.WriteString("\n### Previous Answers\n")
			for i, a := range meta.Answer {
				msg.WriteString(fmt.Sprintf("%d. Q: %s\n   A: %s\n", i+1, a.Question, a.Answer))
			}
		}
	}

	var sb strings.Builder
	if len(meta.Questions) > 0 {
		var answered strings.Builder
		answered.WriteString("\n### Answers\n")
		for i, q := range meta.Questions {
			answered.WriteString(fmt.Sprintf("%d. Q: %s\n", i+1, q.Question))
			if i < len(answers) {
				answered.WriteString(fmt.Sprintf("   A: %s\n", buildResumeAnswer(answers[i])))
			}
		}
		msg.WriteString(answered.String())

		sb.WriteString("[Resumed Task — ask_user response received]\n")
		if askObjective != "" {
			sb.WriteString("\n## Question\n")
			sb.WriteString(askObjective)
			sb.WriteString("\n")
		}
		sb.WriteString(answered.String())
	}

	if len(finished) > 0 {
		section := formatBackgroundSection(finished, running)
		msg.WriteString(section)
		if sb.Len() == 0 {
			sb.WriteString(backgroundResumeHeader(finished))
			sb.WriteString("\n")
			sb.WriteString(section)
		}
	}

	msg.WriteString("\nContinue from where this task was interrupted. Use the completed tool results as ground truth.")

	if len(meta.Questions) > 0 {
		pendingMu.Lock()
		latest, readErr := readPending(filesystem.PendingMetaPath(sessionID, taskHash))
		if readErr != nil {
			latest = meta
		}
		for i, q := range meta.Questions {
			answer := ""
			if i < len(answers) {
				answer = buildResumeAnswer(answers[i])
			}
			latest.Answer = append(latest.Answer, answeredQuestion{Question: q.Question, Answer: answer})
		}
		latest.Questions = nil
		markOnline(sessionID, taskHash)
		if writeErr := writePending(sessionID, taskHash, &latest); writeErr != nil {
			slog.Debug("LoadResumeMessage: move answered questions",
				slog.String("session", sessionID),
				slog.String("task_hash", taskHash),
				slog.String("error", writeErr.Error()))
		}
		pendingMu.Unlock()
	}

	runtime.DropTask(sessionID, taskHash)
	endEvent := agenttypes.Event{
		Type:           agenttypes.EventPendingEnd,
		Text:           taskHash,
		TaskHash:       taskHash,
		PendingSession: sessionID,
	}
	pubsub.Pub(sessionID, endEvent)
	if meta.DeliverTo != "" && meta.DeliverTo != sessionID {
		pubsub.Pub(meta.DeliverTo, endEvent)
	}

	stageBackgroundReport(sessionID, taskHash, sb.String(), finished)
	return msg.String(), sb.String(), nil
}

func deliverFor(ctx context.Context, sessionID string) string {
	if id := agenttypes.DeliverToFrom(ctx); id != "" {
		return id
	}
	return sessionID
}

func originFor(ctx context.Context, sessionID string) string {
	if origin := agenttypes.OriginFrom(ctx); origin != "" {
		return origin
	}
	return runtime.OriginOf(sessionID)
}

func SaveAndEnqueueAskUser(sessionID, origin, deliverTo string, questions []runtime.Question, objective string, completed, nextSteps []string, toolResults []ToolResult, existingTaskHash string, files []string) string {
	taskHash := existingTaskHash
	if taskHash == "" {
		taskHash = go_pkg_utils.UUID()
	}

	pendingMu.Lock()
	var allResults []ToolResult
	var messageID, model, reasoning string
	var mode int
	var allowTurn bool
	var windowHash, workDir string
	taskObjective := objective
	allFiles := files
	if existing, err := readPending(filesystem.PendingMetaPath(sessionID, taskHash)); err == nil {
		mode = existing.Mode
		allowTurn = existing.AllowTurn
		windowHash = existing.WindowHash
		workDir = existing.WorkDir
		if strings.TrimSpace(existing.Objective) != "" {
			taskObjective = existing.Objective
		}
		messageID = existing.MessageID
		model = existing.Model
		reasoning = existing.Reasoning
		allFiles = mergeFiles(existing.Files, files)
		seen := make(map[string]bool, len(toolResults))
		for _, r := range toolResults {
			if r.ID != "" {
				seen[r.ID] = true
			}
		}
		allResults = append(allResults, toolResults...)
		for _, r := range existing.ToolResults {
			if r.ID != "" && !seen[r.ID] {
				allResults = append(allResults, r)
			}
		}
	} else {
		allResults = toolResults
		model, reasoning = configbot.GetModel(sessionID)
	}
	if err := writePending(sessionID, taskHash, &pendingMeta{
		MessageID:    messageID,
		DeliverTo:    deliverTo,
		Model:        model,
		Reasoning:    reasoning,
		Objective:    taskObjective,
		AskObjective: objective,
		Completed:    completed,
		NextSteps:    nextSteps,
		Questions:    questions,
		Files:        allFiles,
		ToolResults:  allResults,
		Mode:         mode,
		AllowTurn:    allowTurn,
		WindowHash:   windowHash,
		WorkDir:      workDir,
	}); err != nil {
		slog.Warn("SaveAndEnqueueAskUser: writePending", slog.String("error", err.Error()))
	}
	pendingMu.Unlock()

	if err := enqueueAskUser(sessionID, origin, deliverTo, taskHash, questions); err != nil {
		slog.Warn("SaveAndEnqueueAskUser: AskAsync", slog.String("error", err.Error()))
	}

	return taskHash
}

func ReenqueueAskUser(sessionID, origin, taskHash string) error {
	questions, err := LoadPendingQuestions(sessionID, taskHash)
	if err != nil {
		return err
	}
	if len(questions) == 0 {
		return msg.New(msg.NotFound, "pending questions", "%q", taskHash)
	}
	return enqueueAskUser(sessionID, origin, sessionID, taskHash, questions)
}

func enqueueAskUser(sessionID, origin, deliverTo, taskHash string, questions []runtime.Question) error {
	onResolve := func(reply runtime.Reply) {
		if reply.Error != nil {
			slog.Warn("ask_user async resolve error",
				slog.String("session", sessionID),
				slog.String("task_hash", taskHash),
				slog.String("error", reply.Error.Error()))
			if errors.Is(reply.Error, runtime.ErrUserCanceled) {
				CleanupPending(sessionID, taskHash)
				runtime.NotifyCanceled(sessionID, taskHash, reply.Error.Error())
			}
			return
		}
		runtime.TriggerResume(sessionID, taskHash, reply.Answers)
	}

	_, err := runtime.AskUser(runtime.Request{
		Kind:      runtime.KindAskUser,
		SessionID: sessionID,
		TaskHash:  taskHash,
		Origin:    origin,
		DeliverTo: deliverTo,
		ToolName:  "ask_user",
		AskUser:   &runtime.UserPayload{Questions: questions},
	}, onResolve)
	return err
}

func AskPrompt(ctx context.Context, sessionID string, questions []runtime.Question) ([]any, error) {
	origin := originFor(ctx, sessionID)
	if !runtime.HasListener(ctx, origin) {
		return nil, msg.New(msg.Unavailable, "ask_user", "requires an interactive channel (TUI / Telegram / Discord)")
	}

	reply, err := runtime.Ask(ctx, runtime.Request{
		Kind:      runtime.KindAskUser,
		SessionID: sessionID,
		Origin:    origin,
		DeliverTo: deliverFor(ctx, sessionID),
		ToolName:  "ask_user",
		AskUser:   &runtime.UserPayload{Questions: questions},
		Inline:    true,
	})
	if err != nil {
		return nil, msg.Trace("runtime: Ask", "", err)
	}
	if reply.Error != nil {
		return nil, msg.Trace("runtime: Ask", "", reply.Error)
	}
	return reply.Answers, nil
}
