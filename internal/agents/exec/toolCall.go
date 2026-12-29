package exec

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	go_llm_router "github.com/pardnchiu/go-llm-router/core"
	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	agentsexecallowtool "github.com/pardnchiu/agenvoy/internal/agents/exec/allow/tool"
	"github.com/pardnchiu/agenvoy/internal/agents/exec/explain"
	agentsexechook "github.com/pardnchiu/agenvoy/internal/agents/exec/hook"
	"github.com/pardnchiu/agenvoy/internal/agents/exec/memory"
	"github.com/pardnchiu/agenvoy/internal/agents/exec/readonly"
	agenttypes "github.com/pardnchiu/agenvoy/internal/agents/types"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/runtime"
	"github.com/pardnchiu/agenvoy/internal/runtime/pubsub"
	"github.com/pardnchiu/agenvoy/internal/session/config"
	sessionlog "github.com/pardnchiu/agenvoy/internal/session/log"
	"github.com/pardnchiu/agenvoy/internal/tools"
	"github.com/pardnchiu/agenvoy/internal/tools/command"
	toolsfile "github.com/pardnchiu/agenvoy/internal/tools/file"
	"github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
	"github.com/pardnchiu/agenvoy/internal/tools/interactive"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	"github.com/pardnchiu/agenvoy/internal/tools/toolcache"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
	"github.com/pardnchiu/agenvoy/internal/utils/secret"
)

const foregroundOrigin = "cli-"

func enqueueAskUser(sessionID, origin, deliverTo, taskHash, rawArgs string, toolResults []interactive.ToolResult, files []string) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("enqueueAskUser panic recovered",
				slog.String("session", sessionID),
				slog.Any("panic", r))
		}
	}()
	var params struct {
		Questions []runtime.Question `json:"questions"`
		State     struct {
			Objective string   `json:"objective"`
			Completed []string `json:"completed"`
			NextSteps []string `json:"next_steps"`
		} `json:"state"`
	}
	if err := json.Unmarshal([]byte(rawArgs), &params); err != nil {
		slog.Debug("json Unmarshal",
			slog.String("error", err.Error()))
		return
	}
	if len(params.Questions) == 0 {
		slog.Debug("ask user no questions")
		return
	}

	hash := interactive.SaveAndEnqueueAskUser(sessionID, origin, deliverTo, params.Questions, params.State.Objective, params.State.Completed, params.State.NextSteps, toolResults, taskHash, files)
	event := agenttypes.Event{Type: agenttypes.EventPending, Text: hash, TaskHash: hash, PendingSession: sessionID}
	sessionlog.Record(sessionID, event)
	pubsub.Pub(sessionID, event)
	if deliverTo != "" && deliverTo != sessionID {
		pubsub.Pub(deliverTo, event)
	}
}

func originFor(ctx context.Context, sessionID string) string {
	if origin := agenttypes.OriginFrom(ctx); origin != "" {
		return origin
	}
	return runtime.OriginOf(sessionID)
}

func windowClosed(ctx context.Context) bool {
	return agenttypes.OriginFrom(ctx) == foregroundOrigin && !runtime.HasListener(ctx, foregroundOrigin)
}

func deliverFor(ctx context.Context, sessionID string) string {
	if id := agenttypes.DeliverToFrom(ctx); id != "" {
		return id
	}
	return sessionID
}

var ErrAskUserInterrupted = errors.New("ask user interrupted")

func toolResults(session *agenttypes.Session) []interactive.ToolResult {
	nameByID := make(map[string]string)
	argsByID := make(map[string]string)
	for _, msg := range session.ToolHistories {
		for _, tc := range msg.ToolCalls {
			nameByID[tc.ID] = tc.Function.Name
			argsByID[tc.ID] = tc.Function.Arguments
		}
	}

	var results []interactive.ToolResult
	for _, msg := range session.ToolResults {
		content, _ := msg.Content.(string)
		results = append(results, interactive.ToolResult{
			Name:   nameByID[msg.ToolCallID],
			ID:     msg.ToolCallID,
			Args:   argsByID[msg.ToolCallID],
			Result: content,
		})
	}
	return results
}

const (
	slotReady          = 0
	slotCached         = 1
	slotSkipped        = 2
	slotSchemaMarked   = 3
	slotValidateFailed = 4
	slotDispatched     = 5
)

type toolSlot struct {
	idx     int
	id      string
	name    string
	args    string
	rawArgs string
	hash    string

	state     int
	preMsg    string
	imageURLs []string

	result     string
	execErr    string
	execErrVal error
	stopErr    error
}

func isNetworkCommand(toolName, toolArgs string) bool {
	if toolName != "run_command" {
		return false
	}
	var p struct {
		Network bool  `json:"network"`
		Sandbox *bool `json:"sandbox"`
	}
	if json.Unmarshal([]byte(toolArgs), &p) != nil {
		return false
	}
	return p.Network && (p.Sandbox == nil || *p.Sandbox)
}

func toolNeedsConfirmation(exec *tooltypes.Executor, toolName, toolArgs string, turnAllowAll bool) bool {
	if turnAllowAll {
		return false
	}
	if toolName == "read_files" && isSensitiveReadFile(toolArgs) {
		return true
	}
	if toolName == "restore_file" && !isReadOnlyMode(toolArgs) || isDestructiveMode(toolArgs) {
		return true
	}
	if toolName == "open_file" && isOpenFileURL(toolArgs) {
		return true
	}
	if toolregister.IsReadOnly(toolName) {
		return false
	}
	if isReadOnlyMode(toolArgs) {
		return false
	}
	if toolName == "http_request" && isGet(toolArgs) {
		return false
	}
	if toolName == "run_command" && readonly.IsRunCommand(toolArgs) {
		return false
	}
	return !agentsexecallowtool.Match(exec.WorkDir, toolName, toolArgs)
}

var readOnlyModes = map[string]bool{
	"list":   true,
	"read":   true,
	"search": true,
}

var destructiveModes = map[string]bool{
	"remove": true,
}

func isDestructiveMode(toolArgs string) bool {
	var p struct {
		Mode string `json:"mode"`
	}
	if json.Unmarshal([]byte(toolArgs), &p) != nil {
		return false
	}
	return destructiveModes[strings.TrimSpace(p.Mode)]
}

func isOpenFileURL(toolArgs string) bool {
	var p struct {
		Path string `json:"path"`
	}
	if json.Unmarshal([]byte(toolArgs), &p) != nil {
		return false
	}
	return toolsfile.IsOpenURL(p.Path)
}

func isReadOnlyMode(toolArgs string) bool {
	var p struct {
		Mode string `json:"mode"`
	}
	if json.Unmarshal([]byte(toolArgs), &p) != nil {
		return false
	}
	return readOnlyModes[strings.TrimSpace(p.Mode)]
}

func invalidateReadFileCache(alreadyCall map[string]string, writeArgsJSON, baseDir string) {
	var p struct {
		Filename string `json:"filename"`
	}
	if json.Unmarshal([]byte(writeArgsJSON), &p) != nil || p.Filename == "" {
		return
	}
	target := cachePath(baseDir, p.Filename)
	for key := range alreadyCall {
		rest, ok := strings.CutPrefix(key, "read_files|")
		if !ok {
			continue
		}
		rest, _, _ = strings.Cut(rest, commandDigestSep)
		var r struct {
			Files []struct {
				Path string `json:"path"`
			} `json:"files"`
		}
		if json.Unmarshal([]byte(rest), &r) != nil {
			delete(alreadyCall, key)
			continue
		}
		for _, f := range r.Files {
			if cachePath(baseDir, f.Path) == target {
				delete(alreadyCall, key)
				break
			}
		}
	}
}

func readFilesDigest(args, baseDir string) string {
	var p struct {
		Files []struct {
			Path string `json:"path"`
		} `json:"files"`
	}
	if json.Unmarshal([]byte(args), &p) != nil {
		return ""
	}
	var sb strings.Builder
	for _, f := range p.Files {
		info, err := os.Stat(cachePath(baseDir, f.Path))
		if err != nil {
			sb.WriteString("-;")
			continue
		}
		fmt.Fprintf(&sb, "%d:%d;", info.ModTime().UnixNano(), info.Size())
	}
	return sb.String()
}

func cachePath(baseDir, path string) string {
	abs := go_pkg_utils.AbsPath(baseDir, path)
	if real, err := go_pkg_filesystem.RealPath(abs); err == nil {
		return real
	}
	return abs
}

var isWriteLikeTool = map[string]bool{
	"write_file":   true,
	"write_skill":  true,
	"write_hook":   true,
	"write_tool":   true,
	"write_result": true,
}

func truncateWriteArgs(argsJSON string) string {
	var m map[string]any
	if json.Unmarshal([]byte(argsJSON), &m) != nil {
		return argsJSON
	}

	kept := map[string]any{}
	for key, value := range m {
		if key == "content" || key == "write_content" || key == "patch_contents" {
			continue
		}
		kept[key] = value
	}
	if targets, ok := m["patch_contents"].([]any); ok {
		kept["edits"] = len(targets)
	}
	if content, ok := m["content"].(string); ok {
		kept["wrote_bytes"] = len(content)
	}
	if content, ok := m["write_content"].(string); ok {
		kept["wrote_bytes"] = len(content)
	}

	out, err := json.Marshal(kept)
	if err != nil {
		return argsJSON
	}
	return string(out)
}

func isSensitiveReadFile(argsJSON string) bool {
	var p struct {
		Files []struct {
			Path string `json:"path"`
		} `json:"files"`
	}
	if json.Unmarshal([]byte(argsJSON), &p) != nil {
		return false
	}
	for _, f := range p.Files {
		if f.Path != "" && filesystem.IsSensitivePath(f.Path) {
			return true
		}
	}
	return false
}

func isGet(argsJSON string) bool {
	var p struct {
		Method string `json:"method"`
	}
	if json.Unmarshal([]byte(argsJSON), &p) != nil {
		return false
	}
	return p.Method == "" || strings.EqualFold(p.Method, "GET")
}

func toolCall(ctx context.Context, exec *tooltypes.Executor, hooks map[string]agentsexechook.Script, choice go_llm_router.OutputChoices, sessionData *agenttypes.Session, events chan<- agenttypes.Event, usage, totals go_llm_router.Usage, allowAll bool, alreadyCall map[string]string, turnAllowAll *bool) (*agenttypes.Session, map[string]string, error) {
	sessionData.ToolHistories = append(sessionData.ToolHistories, choice.Message)
	exec.BackgroundGroup = go_pkg_utils.UUID()

	calls := choice.Message.ToolCalls
	slots := make([]toolSlot, len(calls))
	activatedInBatch := make(map[string]bool)

	for i, tool := range calls {
		toolID := strings.TrimSpace(tool.ID)
		toolArg := strings.TrimSpace(tool.Function.Arguments)
		var argObject map[string]any
		if toolArg != "" && json.Unmarshal([]byte(toolArg), &argObject) != nil {
			calls[i].Function.Arguments = "{}"
		}
		toolName := strings.TrimSpace(tool.Function.Name)
		if idx := strings.Index(toolName, "<|"); idx != -1 {
			toolName = toolName[:idx]
		}
		wrapped := toolName == "run_tool"
		rawArgs := ""
		if wrapped {
			name, args, err := unwrapRunTool(exec, toolArg)
			if err != nil {
				slots[i] = toolSlot{
					idx:     i,
					id:      toolID,
					name:    toolName,
					args:    toolArg,
					rawArgs: toolArg,
					state:   slotValidateFailed,
					preMsg:  fmt.Sprintf("tool=run_tool failed: %s", err.Error()),
				}
				continue
			}
			rawArgs = toolArg
			toolName, toolArg = name, args
		}
		hashArg := toolArg
		var argMap map[string]any
		if json.Unmarshal([]byte(toolArg), &argMap) == nil {
			if normalized, err := json.Marshal(argMap); err == nil {
				hashArg = string(normalized)
			}
		}
		hash := fmt.Sprintf("%v|%v", toolName, hashArg)
		cmdDigest := ""
		if toolName == "run_command" {
			if cmdDigest = commandFileDigest(toolArg, exec.WorkDir); cmdDigest != "" {
				hash += commandDigestSep + cmdDigest
			}
		}
		if toolName == "read_files" {
			hash += commandDigestSep + readFilesDigest(toolArg, boundary.BaseDir(exec.WorkDir))
		}

		slots[i] = toolSlot{
			idx:     i,
			id:      toolID,
			name:    toolName,
			args:    toolArg,
			rawArgs: rawArgs,
			hash:    hash,
			state:   slotReady,
		}

		interactive.RecordToolAttempt(exec.SessionID, exec.PendingTask, interactive.ToolAttempt{
			Name: toolName,
			ID:   toolID,
			Args: toolArg,
		})

		if !wrapped && !slices.ContainsFunc(exec.Tools, func(t go_llm_router.Tool) bool { return t.Function.Name == toolName }) {
			reason := ""
			switch {
			case exec.ExcludeTools[toolName]:
				reason = fmt.Sprintf("tool=%s failed: %s is not available in this session", toolName, toolName)
			case slices.ContainsFunc(exec.AllTools, func(t go_llm_router.Tool) bool { return t.Function.Name == toolName }):
				reason = fmt.Sprintf("tool=%s failed: %s is not callable directly. Fetch its schema with find_tools, then call run_tool(name=%s, args=...).", toolName, toolName, toolName)
			}
			if reason != "" {
				slots[i].state = slotValidateFailed
				slots[i].preMsg = reason
				continue
			}
		}

		if cached, ok := alreadyCall[hash]; ok && cached != "" {
			slots[i].state = slotCached
			slots[i].preMsg = fmt.Sprintf(repeatCallErr, toolName, toolName)
			exec.RepeatHit = true
			exec.RepeatHits++
			continue
		}
		if toolName == "run_command" && isSimilarCommand(alreadyCall, toolArg, cmdDigest) {
			slots[i].state = slotCached
			slots[i].preMsg = fmt.Sprintf(similarCallErr, toolName, toolName)
			exec.RepeatHit = true
			exec.RepeatHits++
			continue
		}

		exec.ToolsMu.Lock()
		unmarked := exec.UnmarkedTools[toolName]
		exec.ToolsMu.Unlock()
		if unmarked || activatedInBatch[toolName] {
			schema := ""
			if unmarked {
				activateArgs, _ := json.Marshal(map[string]any{"mode": "search", "names": []string{toolName}})
				out, err := toolregister.Dispatch(ctx, exec, "find_tools", activateArgs)
				if err != nil {
					slog.Warn("tool schema marking failed",
						slog.String("name", toolName),
						slog.String("error", err.Error()))
				}
				schema = out
				exec.ToolsMu.Lock()
				delete(exec.UnmarkedTools, toolName)
				exec.ToolsMu.Unlock()
			}
			activatedInBatch[toolName] = true
			reinvoke := toolName
			if wrapped {
				reinvoke = "run_tool(name=" + toolName + ")"
			}
			slots[i].state = slotSchemaMarked
			slots[i].preMsg = fmt.Sprintf("[%s] tool schema below. Re-invoke %s with the correct arguments — the previous call was made before its schema was fetched.\n%s", toolName, reinvoke, schema)
			continue
		}

		if !toolregister.Exists(toolName) {
			events <- agenttypes.Event{
				Type:     agenttypes.EventToolCall,
				ToolName: toolName,
				ToolArgs: toolArg,
				ToolID:   toolID,
			}
			slots[i].state = slotValidateFailed
			slots[i].preMsg = fmt.Sprintf("tool=%s failed: not exist: %s. Look up available tools with find_tools.", toolName, toolName)
			continue
		}

		if earlyErr := validateToolArgs(exec, toolName, toolArg); earlyErr != "" {
			events <- agenttypes.Event{
				Type:     agenttypes.EventToolCall,
				ToolName: toolName,
				ToolArgs: toolArg,
				ToolID:   toolID,
			}
			content := fmt.Sprintf("tool=%s failed: %s", toolName, earlyErr)
			slots[i].state = slotValidateFailed
			slots[i].preMsg = content
			continue
		}

		if isNetworkCommand(toolName, toolArg) {
			if cfg, err := config.Load(); err == nil && cfg.CommandNetOff {
				events <- agenttypes.Event{
					Type:     agenttypes.EventToolCall,
					ToolName: toolName,
					ToolArgs: toolArg,
					ToolID:   toolID,
				}
				slots[i].state = slotValidateFailed
				slots[i].preMsg = fmt.Sprintf("tool=%s failed: [Denied] network: Command network is disabled by the user (/config → Command network), so network: true is not allowed and this call was not run; retry only with network: false", toolName)
				continue
			}
		}

		restrictedPaths := boundary.Restricted(exec.SessionID, exec.WorkDir, toolName, toolArg)
		unsandboxed := command.RestrictedRunCommand(toolName, toolArg)
		restrictedList := append(outsideHome(restrictedPaths), unsandboxed...)
		trust, _ := ctx.Value(TrustCtxKey{}).(bool)
		if trust {
			unsandboxed = slices.DeleteFunc(slices.Clone(unsandboxed), func(one string) bool {
				return !strings.HasPrefix(one, "sudo: ")
			})
			restrictedList = unsandboxed
		}
		unscoped := agenttypes.SubagentFrom(ctx) || IsSchedule(ctx)
		scoped := allowAll && !unscoped
		autoAllow := allowAll && (!scoped || filesystem.WorkDirAllowsAll(exec.WorkDir))
		allowTurn := trust || *turnAllowAll || autoAllow
		allowRead := allowTurn && (toolName == "read_files" || toolName == "find_files")
		restricted := len(restrictedList) > 0 || len(restrictedPaths) > 0 && !allowTurn && !allowRead

		needsConfirm := !trust && !allowRead && toolNeedsConfirmation(exec, toolName, toolArg, allowTurn)
		var outsidePaths []string
		risky := false
		if !restricted && allowTurn && !trust {
			if !allowRead && !unscoped && toolNeedsConfirmation(exec, toolName, toolArg, false) {
				outsidePaths = boundary.OutsideWorkDir(exec.SessionID, exec.WorkDir, toolName, toolArg)
			}
			irreversible := len(unsandboxed) == 0 && isMutatingCommand(toolName, toolArg) && isIrreversibleCommand(toolName, toolArg)
			sensitive := !allowRead && len(restrictedPaths) > 0
			if len(outsidePaths) > 0 || irreversible || sensitive {
				unsafe, decided := unsafeByDecision(ctx, sessionData.ID, exec, toolName, toolArg, append(slices.Clone(outsidePaths), restrictedPaths...), irreversible)
				risky = !decided || unsafe
			}
			if !risky {
				outsidePaths = nil
			}
		}
		if !risky && !restricted && !needsConfirm && len(restrictedPaths) > 0 {
			boundary.Grant(exec.SessionID, restrictedPaths...)
		}
		if risky || restricted || needsConfirm {
			proceed := true
			approved := false
			verified := false
			reason := ""
			origin := originFor(ctx, sessionData.ID)
			if agenttypes.NoPromptFrom(ctx) {
				proceed = false
				reason = "a background subagent leg cannot ask the user for confirmation; return what you gathered and state that this call still needs the user's approval"
			} else if mode := agenttypes.AutoModeFrom(ctx); mode != agenttypes.AutoModeOff {
				var missing []string
				if (needsConfirm || risky || len(outsidePaths) > 0) && mode&agenttypes.AutoModeAllowEdit == 0 {
					missing = append(missing, "enable_edit: true (this run is read-only: writes and non-read-only commands are refused)")
				}
				if len(restrictedList) > 0 && mode&agenttypes.AutoModeSkipSandbox == 0 {
					missing = append(missing, "agen -p --skip-sandbox in a terminal (paths outside $HOME, sudo, sandbox: false; not available over HTTP)")
				}
				if len(missing) == 0 {
					approved = true
					verified = len(restrictedList) > 0
				} else {
					proceed = false
					reason = "this auto-mode run cannot approve this call; rerun with " + strings.Join(missing, " and ")
				}
			} else if windowClosed(ctx) {
				events <- agenttypes.Event{
					Type:     agenttypes.EventToolSkipped,
					ToolName: toolName,
					ToolArgs: toolArg,
					ToolID:   toolID,
					Text:     "the window that started this task is closed; task kept as pending",
				}
				if exec.CancelExecution != nil {
					exec.CancelExecution()
				}
				return sessionData, alreadyCall, msg.New(msg.Unavailable, "tool confirmation", "the window that started this task is closed; resume from pending to continue")
			} else if runtime.HasListener(ctx, origin) {
				askCtx, cancelAsk := context.WithCancel(ctx)
				if agenttypes.OriginFrom(ctx) != foregroundOrigin {
					askCtx, cancelAsk = context.WithTimeout(ctx, configs.CONFIRM_TIMEOUT)
				}
				explanation := explain.Command(ctx, sessionData.ID, exec.Objective, toolName, toolArg)
				reply, err := runtime.Ask(askCtx, runtime.Request{
					Kind:       runtime.KindToolConfirm,
					SessionID:  sessionData.ID,
					Origin:     origin,
					DeliverTo:  deliverFor(ctx, sessionData.ID),
					ToolName:   toolName,
					ToolArgs:   toolArg,
					Restricted: restrictedList,
					Explain:    explanation,
				})
				cancelAsk()
				if errors.Is(err, context.DeadlineExceeded) {
					events <- agenttypes.Event{
						Type:     agenttypes.EventToolSkipped,
						ToolName: toolName,
						ToolArgs: toolArg,
						ToolID:   toolID,
						Text:     "no answer within " + configs.CONFIRM_TIMEOUT.String() + "; task kept as pending",
					}
					if exec.CancelExecution != nil {
						exec.CancelExecution()
					}
					return sessionData, alreadyCall, msg.New(msg.Timeout, "tool confirmation", "timed out after %s; resume from pending to continue", configs.CONFIRM_TIMEOUT)
				}
				if errors.Is(err, context.Canceled) {
					if errors.Is(context.Cause(ctx), runtime.ErrUserCanceled) {
						interactive.CancelPending(sessionData.ID, exec.PendingTask)
					}
					return sessionData, alreadyCall, err
				}
				if err == nil && reply.Error != nil {
					events <- agenttypes.Event{
						Type:     agenttypes.EventToolSkipped,
						ToolName: toolName,
						ToolArgs: toolArg,
						ToolID:   toolID,
						Text:     reply.Error.Error(),
					}
					if errors.Is(reply.Error, runtime.ErrUserCanceled) {
						interactive.CancelPending(sessionData.ID, exec.PendingTask)
					}
					if exec.CancelExecution != nil {
						exec.CancelExecution()
					}
					return sessionData, alreadyCall, reply.Error
				}
				if err != nil {
					proceed = false
				} else {
					proceed = reply.Approve
					approved = reply.Approve
					verified = reply.Verified
					reason = reply.Reason
					if reply.Approve && reply.Remember {
						if _, err = agentsexecallowtool.Toggle(toolName, toolArg, exec.WorkDir); err != nil {
							slog.Warn("appendAllowListRule",
								slog.String("session", sessionData.ID),
								slog.String("error", err.Error()))
						}
					}
					if reply.Approve && reply.AllowTurn {
						*turnAllowAll = true
						interactive.SetPendingAllowTurn(sessionData.ID, exec.PendingTask)
					}
				}
			}
			if approved && len(restrictedList) > 0 && !verified {
				proceed = false
				approved = false
				reason = fmt.Sprintf("this needs system password verification, which this channel cannot collect: %s", strings.Join(restrictedList, ", "))
			}
			if proceed && len(unsandboxed) > 0 && !verified {
				proceed = false
				approved = false
				reason = "running outside the sandbox needs the user's system password, and it was not verified"
			}
			if !proceed {
				message := "The user declined this call; move on to the next step."
				if reason != "" {
					message = fmt.Sprintf("The user declined this call: %s; move on to the next step.", reason)
				}
				events <- agenttypes.Event{
					Type:     agenttypes.EventToolSkipped,
					ToolName: toolName,
					ToolArgs: toolArg,
					ToolID:   toolID,
					Text:     reason,
				}
				slots[i].state = slotSkipped
				slots[i].preMsg = message
				continue
			}
			if approved {
				boundary.Grant(exec.SessionID, restrictedPaths...)
				boundary.Grant(exec.SessionID, outsidePaths...)
			}
		}

	}

	for i := range slots {
		slot := &slots[i]
		if slot.state == slotReady && slot.name == "ask_user" && agenttypes.OriginFrom(ctx) != foregroundOrigin {
			var imageURLs []string
			for j := range slots {
				cs := &slots[j]
				if cs.state == slotReady || cs.name == "ask_user" {
					continue
				}
				content := cs.preMsg
				msg := go_llm_router.Message{
					Role:       "tool",
					Content:    content,
					ToolCallID: cs.id,
				}
				switch cs.state {
				case slotCached:
					imageURLs = append(imageURLs, cs.imageURLs...)
					sessionData.ToolHistories = append(sessionData.ToolHistories, msg)
				default:
					sessionData.ToolResults = append(sessionData.ToolResults, msg)
					sessionData.ToolHistories = append(sessionData.ToolHistories, msg)
				}
			}
			appendImageMessage(sessionData, imageURLs)

			toolResults := toolResults(sessionData)

			enqueueAskUser(sessionData.ID, originFor(ctx, sessionData.ID), deliverFor(ctx, sessionData.ID), exec.PendingTask, slot.args, toolResults, exec.EditedFiles())
			if exec.CancelExecution != nil {
				exec.CancelExecution()
			}
			return sessionData, alreadyCall, ErrAskUserInterrupted
		}
	}

	var wg sync.WaitGroup
	toolSlots := make(chan struct{}, configs.MAX_CONCURRENT_TOOLS)
	for i := range slots {
		s := &slots[i]
		if s.state != slotReady {
			continue
		}
		if toolregister.IsBackground(s.name) {
			go runToolExec(ctx, exec, hooks, s, events, usage, totals)
			s.result = "ok"
			s.state = slotDispatched
			continue
		}
		if toolregister.IsConcurrent(s.name) || (s.name == "run_command" && readonly.IsRunCommand(s.args)) {
			wg.Add(1)
			go func(s *toolSlot) {
				defer wg.Done()
				toolSlots <- struct{}{}
				defer func() { <-toolSlots }()
				runToolExec(ctx, exec, hooks, s, events, usage, totals)
			}(s)
			s.state = slotDispatched
			continue
		}
	}
	for i := range slots {
		s := &slots[i]
		if s.state != slotReady {
			continue
		}
		runToolExec(ctx, exec, hooks, s, events, usage, totals)
	}
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return sessionData, alreadyCall, err
	}

	for i := range slots {
		if s := &slots[i]; s.stopErr != nil && !toolregister.IsBackground(s.name) {
			return sessionData, alreadyCall, s.stopErr
		}
	}

	var imageURLs []string
	for i := range slots {
		s := &slots[i]
		switch s.state {
		case slotCached:
			imageURLs = append(imageURLs, s.imageURLs...)
			sessionData.ToolHistories = append(sessionData.ToolHistories, go_llm_router.Message{
				Role:       "tool",
				Content:    s.preMsg,
				ToolCallID: s.id,
			})
			continue
		case slotSkipped, slotSchemaMarked, slotValidateFailed:
			if s.state == slotValidateFailed && s.rawArgs != "" {
				events <- agenttypes.Event{
					Type:     agenttypes.EventExecError,
					ToolName: "run_tool",
					Text:     "rejected; raw arguments: " + go_pkg_utils.TruncateString(s.rawArgs, configs.MAX_PENDING_ARGS_BYTES),
				}
			}
			msg := go_llm_router.Message{
				Role:       "tool",
				Content:    s.preMsg,
				ToolCallID: s.id,
			}
			sessionData.ToolResults = append(sessionData.ToolResults, msg)
			sessionData.ToolHistories = append(sessionData.ToolHistories, msg)
			continue
		}

		result := s.result
		historyResult := ""
		if s.execErr != "" {
			hint := memory.Search(ctx, s.name, s.execErr, 3)
			if hint != "" {
				result = fmt.Sprintf("tool=%s failed: %s\nrelated_errors: %s", s.name, s.execErr, hint)
			} else {
				result = fmt.Sprintf("tool=%s failed: %s", s.name, s.execErr)
			}
			result += failureNext(s.name, s.execErr)
		} else if result == "" || result == "no data" {
			if hint := memory.Search(ctx, s.name, "no data", 3); hint != "" {
				result = hint
			} else {
				result = "no data"
			}
		}
		result = capToolResult(exec.SessionID, s.id, result)

		if (s.name == "write_file" || s.name == "restore_file") && s.execErr == "" {
			invalidateReadFileCache(alreadyCall, s.args, boundary.BaseDir(exec.WorkDir))
		}
		if isWriteLikeTool[s.name] && s.execErr == "" {
			calls[i].Function.Arguments = truncateWriteArgs(calls[i].Function.Arguments)
		}
		if !isWriteLikeTool[s.name] || s.execErr == "" {
			alreadyCall[s.hash] = result
		}
		if images, _ := splitImageResult(result); s.execErr == "" && len(images) == 0 && toolcache.IsCacheable(s.name, s.args) {
			toolcache.Store(exec.SessionID, s.id, s.name, s.args, result)
		}

		events <- agenttypes.Event{
			Type:     agenttypes.EventToolResult,
			ToolName: s.name,
			ToolArgs: s.args,
			ToolID:   s.id,
			Result:   result,
		}

		toolMsgContent := strings.TrimSpace(fmt.Sprintf("[%s] %s", s.name, result))
		if images, rest := splitImageResult(result); len(images) > 0 {
			toolMsgContent = imageLoadedMessage(s.name, len(images), rest)
			imageURLs = append(imageURLs, images...)
		}
		toolMsg := go_llm_router.Message{
			Role:       "tool",
			Content:    toolMsgContent,
			ToolCallID: s.id,
		}
		sessionData.ToolResults = append(sessionData.ToolResults, toolMsg)
		if historyResult != "" {
			sessionData.ToolHistories = append(sessionData.ToolHistories, go_llm_router.Message{
				Role:       "tool",
				Content:    historyResult,
				ToolCallID: s.id,
			})
		} else {
			sessionData.ToolHistories = append(sessionData.ToolHistories, toolMsg)
		}
	}
	appendImageMessage(sessionData, imageURLs)

	return sessionData, alreadyCall, nil
}

var unsafeFileChar = regexp.MustCompile(`[^A-Za-z0-9_-]`)

func capToolResult(sessionID, toolID, result string) string {
	limit := configs.MAX_TOOL_RESULT_BYTES
	if len(result) <= limit {
		return result
	}
	if images, _ := splitImageResult(result); len(images) > 0 {
		return result
	}

	head := strings.ToValidUTF8(result[:limit*3/4], "")
	tail := strings.ToValidUTF8(result[len(result)-limit/4:], "")
	note := fmt.Sprintf("[truncated %d of %d bytes", len(result)-len(head)-len(tail), len(result))
	if sessionID != "" {
		dir := filepath.Join(filesystem.SessionDir(sessionID), "tool_output")
		path := filepath.Join(dir, unsafeFileChar.ReplaceAllString(toolID, "_")+".txt")
		if err := os.MkdirAll(dir, 0o700); err == nil {
			if err := os.WriteFile(path, []byte(result), 0o600); err == nil {
				note += "; full output saved to " + path + ", read the part you need with read_files"
			}
		}
	}
	return head + "\n...\n" + note + "]\n...\n" + tail
}

func failToolEvent(exec *tooltypes.Executor, s *toolSlot, events chan<- agenttypes.Event, err error) {
	s.execErr = err.Error()
	s.execErrVal = err
	go interactive.AppendToolResult(exec.SessionID, exec.PendingTask, interactive.ToolResult{
		Name:   s.name,
		ID:     s.id,
		Args:   s.args,
		Result: "error: " + err.Error(),
	}, exec.EditedFiles())
	events <- agenttypes.Event{
		Type:     agenttypes.EventToolCallEnd,
		ToolName: s.name,
		ToolID:   s.id,
	}
}

func runToolExec(ctx context.Context, exec *tooltypes.Executor, hooks map[string]agentsexechook.Script, s *toolSlot, events chan<- agenttypes.Event, usage, totals go_llm_router.Usage) {
	defer func() {
		r := recover()
		if r == nil {
			return
		}
		slog.Error("runToolExec panic recovered",
			slog.String("tool", s.name),
			slog.Any("panic", r))
		failToolEvent(exec, s, events, msg.New(msg.Internal, "tool "+s.name, "panicked: %v", r))
	}()
	events <- agenttypes.Event{
		Type:     agenttypes.EventToolCall,
		ToolName: s.name,
		ToolArgs: s.args,
		ToolID:   s.id,
	}
	events <- agenttypes.Event{
		Type:     agenttypes.EventToolCallStart,
		ToolName: s.name,
		ToolID:   s.id,
	}
	var progressMu sync.Mutex
	progressDone := false
	redactChunk := secret.Stream()
	progressCtx := tooltypes.WithProgress(ctx, func(chunk string) {
		progressMu.Lock()
		defer progressMu.Unlock()
		if progressDone {
			return
		}
		if chunk = redactChunk(chunk); chunk == "" {
			return
		}
		events <- agenttypes.Event{
			Type:     agenttypes.EventToolProgress,
			ToolName: s.name,
			ToolID:   s.id,
			Text:     chunk,
		}
	})
	hookMeta := agentsexechook.Meta{SessionID: exec.SessionID, TaskHash: exec.PendingTask, ToolName: s.name, ToolArgs: s.args, OutputTotals: totals.Output, Events: events}
	hookMeta.InputTotals, hookMeta.HitTotals = agenttypes.InputTotals(&totals)
	if pass, message := agentsexechook.Run(ctx, hooks, agentsexechook.BeforeToolCall, hookMeta); !pass {
		// NOTE: 不停止任務，而是不繼續呼叫當前工具
		failToolEvent(exec, s, events, hookToolStop(agentsexechook.BeforeToolCall, s.name, message))
		return
	}
	toolStart := time.Now()
	result, err := tools.Execute(progressCtx, exec, s.name, json.RawMessage(s.args))
	progressMu.Lock()
	progressDone = true
	progressMu.Unlock()
	if err != nil {
		hookMeta.Error = err
		s.stopErr = agentsexechook.Stop(ctx, hooks, agentsexechook.AfterToolError, hookMeta)
		failToolEvent(exec, s, events, err)
		return
	}
	hookMeta.Result = result
	hookMeta.Duration = time.Since(toolStart)
	hookMeta.InputTokens, hookMeta.Hit = agenttypes.InputTotals(&usage)
	hookMeta.OutputTokens = usage.Output
	// NOTE: 不停止任務，而是告知當前工具停止呼叫
	if pass, message := agentsexechook.Run(ctx, hooks, agentsexechook.AfterToolCall, hookMeta); !pass {
		AppendSteer(exec.SessionID, agenttypes.WindowHash(ctx), hookToolStop(agentsexechook.AfterToolCall, s.name, message).Error())
	}
	if s.name == "ask_user" {
		hookMeta.Answers = agentsexechook.Answers(s.args, result)
		s.stopErr = agentsexechook.Stop(ctx, hooks, agentsexechook.AfterAskUser, hookMeta)
	}

	if result != "" {
		events <- agenttypes.Event{
			Type:     agenttypes.EventToolCallText,
			ToolName: s.name,
			ToolID:   s.id,
			Text:     result,
		}
	}
	s.result = result
	go interactive.AppendToolResult(exec.SessionID, exec.PendingTask, interactive.ToolResult{
		Name:   s.name,
		ID:     s.id,
		Args:   s.args,
		Result: result,
	}, exec.EditedFiles())
	if s.name == "write_todo" {
		if todos := interactive.LoadTodos(exec.SessionID, exec.PendingTask); len(todos) > 0 {
			events <- agenttypes.Event{
				Type:  agenttypes.EventTodoUpdate,
				Todos: todos,
			}
		}
	}
	events <- agenttypes.Event{
		Type:     agenttypes.EventToolCallEnd,
		ToolName: s.name,
		ToolID:   s.id,
	}
}

func unwrapRunTool(exec *tooltypes.Executor, args string) (string, string, error) {
	var params struct {
		Name string         `json:"name"`
		Args map[string]any `json:"args"`
	}
	if err := json.Unmarshal([]byte(args), &params); err != nil {
		return "", "", msg.Wrap(msg.Invalid, "json: Unmarshal", "run_tool args", err)
	}

	name := strings.TrimSpace(params.Name)
	switch {
	case name == "":
		return "", "", msg.New(msg.Invalid, "run_tool name", "required")
	case name == "run_tool":
		return "", "", msg.New(msg.Invalid, "run_tool name", "run_tool cannot run itself")
	case exec.ExcludeTools[name]:
		return "", "", msg.New(msg.Denied, "tool", "%s is not available in this session", name)
	case !slices.ContainsFunc(exec.AllTools, func(t go_llm_router.Tool) bool { return t.Function.Name == name }):
		return "", "", msg.New(msg.NotFound, "tool", "not exist: %s; look it up with find_tools", name)
	}

	if params.Args == nil {
		var fields map[string]json.RawMessage
		_ = json.Unmarshal([]byte(args), &fields)
		delete(fields, "name")
		delete(fields, "args")
		if raw, ok := fields["parameters"]; ok && len(fields) == 1 && json.Unmarshal(raw, &params.Args) == nil && params.Args != nil {
			delete(fields, "parameters")
		}
		if len(fields) > 0 {
			return "", "", msg.New(msg.Invalid, "run_tool args", "missing; received keys %v instead. Put the tool's arguments inside the \"args\" object: run_tool(name=%q, args={...})", slices.Sorted(maps.Keys(fields)), name)
		}
		if params.Args == nil {
			params.Args = map[string]any{}
		}
	}
	raw, err := json.Marshal(params.Args)
	if err != nil {
		return "", "", msg.Wrap(msg.Internal, "json: Marshal", "run_tool args", err)
	}
	return name, string(raw), nil
}

func validateToolArgs(exec *tooltypes.Executor, toolName, args string) string {
	if exec == nil {
		return ""
	}
	required := requiredFields(exec, toolName)
	if len(required) == 0 {
		return ""
	}

	args = strings.TrimSpace(args)
	var parsed map[string]any
	if args != "" && args != "null" {
		if err := json.Unmarshal([]byte(args), &parsed); err != nil {
			return fmt.Sprintf("invalid JSON for %s: %s. Re-send arguments as a JSON object with required fields: %s",
				toolName, err.Error(), strings.Join(required, ", "))
		}
	}

	var missing []string
	for _, f := range required {
		v, ok := parsed[f]
		if !ok {
			missing = append(missing, f)
			continue
		}
		if s, isStr := v.(string); isStr && strings.TrimSpace(s) == "" {
			missing = append(missing, f)
		}
	}
	if len(missing) == 0 {
		return ""
	}
	return fmt.Sprintf("missing required field(s) %s for %s. All required fields: %s",
		strings.Join(missing, ", "), toolName, strings.Join(required, ", "))
}

func requiredFields(exec *tooltypes.Executor, toolName string) []string {
	lookup := func(list []go_llm_router.Tool) []string {
		for _, t := range list {
			if t.Function.Name != toolName {
				continue
			}
			if len(t.Function.Parameters) == 0 {
				return nil
			}
			var schema struct {
				Required []string `json:"required"`
			}
			if err := json.Unmarshal(t.Function.Parameters, &schema); err != nil {
				return nil
			}
			return schema.Required
		}
		return nil
	}
	if r := lookup(exec.AllTools); len(r) > 0 {
		return r
	}
	return lookup(exec.Tools)
}

func splitImageResult(result string) (images []string, rest string) {
	trimmed := strings.TrimSpace(result)
	if strings.HasPrefix(trimmed, "data:image/") {
		return []string{trimmed}, ""
	}
	if !strings.HasPrefix(trimmed, "{") {
		return nil, result
	}

	var dic map[string]string
	if json.Unmarshal([]byte(trimmed), &dic) != nil {
		return nil, result
	}

	kept := make(map[string]string, len(dic))
	for _, path := range slices.Sorted(maps.Keys(dic)) {
		if strings.HasPrefix(dic[path], "data:image/") {
			images = append(images, dic[path])
			continue
		}
		kept[path] = dic[path]
	}
	if len(images) == 0 {
		return nil, result
	}
	if len(kept) == 0 {
		return images, ""
	}
	raw, err := json.Marshal(kept)
	if err != nil {
		return images, result
	}
	return images, string(raw)
}

func imageLoadedMessage(toolName string, count int, rest string) string {
	msg := fmt.Sprintf("[%s] %d image(s) loaded", toolName, count)
	if rest != "" {
		msg += " " + rest
	}
	return msg
}

func appendImageMessage(session *agenttypes.Session, dataURLs []string) {
	if len(dataURLs) == 0 {
		return
	}
	parts := make([]go_llm_router.ContentPart, 0, len(dataURLs))
	for _, url := range dataURLs {
		parts = append(parts, go_llm_router.ContentPart{
			Type:     "image_url",
			ImageURL: &go_llm_router.ImageURL{URL: url, Detail: "auto"},
		})
	}
	session.ToolHistories = append(session.ToolHistories, go_llm_router.Message{Role: "user", Content: parts})
}

var commandDigits = regexp.MustCompile(`\d+`)

var credentialFailure = regexp.MustCompile(`(?i)\b40[13]\b|unauthori[sz]ed|forbidden|api[ _-]?key|(access|auth|bearer|expired|missing) token|invalid_token|token (expired|missing|revoked)`)

var sandboxUnavailable = regexp.MustCompile(`^\[[A-Z][a-z ]+\] go_pkg_sandbox: Wrap: \[Unavailable\] sandbox:`)

const (
	repeatCallErr = "tool=%s failed: [Conflict] %s: identical call already made in this task, so it was not run; its result is already above"
	repeatLimit   = 5

	similarCallErr          = "tool=%s failed: [Conflict] %s: same command as one already run in this task with only paths, names or numbers changed, so it was not run; its result is already above — put the variants in one script or change approach"
	similarCommandThreshold = 0.75
	similarCommandMinTokens = 3

	commandDigestSep      = "\x00files:"
	commandDigestMaxFiles = 16
	commandDigestMaxBytes = 1 << 20
)

func isSimilarCommand(alreadyCall map[string]string, args, digest string) bool {
	cur := commandTokens(args)
	if len(cur) < similarCommandMinTokens {
		return false
	}
	for key, cached := range alreadyCall {
		rest, ok := strings.CutPrefix(key, "run_command|")
		if !ok || cached == "" {
			continue
		}
		rest, prevDigest, _ := strings.Cut(rest, commandDigestSep)
		if prevDigest != digest {
			continue
		}
		prev := commandTokens(rest)
		inter := 0
		for tok := range cur {
			if _, hit := prev[tok]; hit {
				inter++
			}
		}
		if float64(inter)/float64(len(cur)+len(prev)-inter) >= similarCommandThreshold {
			return true
		}
	}
	return false
}

func commandTokens(args string) map[string]struct{} {
	var p struct {
		Argv []string `json:"argv"`
	}
	if json.Unmarshal([]byte(args), &p) != nil {
		return nil
	}
	argv := p.Argv
	if len(argv) >= 3 && (argv[0] == "sh" || argv[0] == "bash") && argv[1] == "-c" {
		argv = argv[2:]
	}
	tokens := make(map[string]struct{})
	for _, part := range argv {
		for tok := range strings.FieldsFuncSeq(part, isCommandSeparator) {
			switch {
			case strings.Contains(tok, "/"):
				tok = "<path>"
			default:
				tok = commandDigits.ReplaceAllString(tok, "<n>")
			}
			tokens[tok] = struct{}{}
		}
	}
	return tokens
}

func commandFileDigest(args, workDir string) string {
	var p struct {
		Argv []string `json:"argv"`
	}
	if json.Unmarshal([]byte(args), &p) != nil {
		return ""
	}
	dir := workDir
	seen := map[string]bool{}
	sum := sha256.New()
	count := 0
	for _, part := range p.Argv {
		tokens := slices.Collect(strings.FieldsFuncSeq(part, isCommandSeparator))
		for i, tok := range tokens {
			if tok == "cd" && i+1 < len(tokens) {
				next := tokens[i+1]
				if !filepath.IsAbs(next) {
					next = filepath.Join(dir, next)
				}
				dir = next
				continue
			}
			path := tok
			if !filepath.IsAbs(path) {
				path = filepath.Join(dir, path)
			}
			if seen[path] || count >= commandDigestMaxFiles {
				continue
			}
			absPath, err := go_pkg_filesystem.RealPath(path)
			if err != nil || filesystem.IsDeniedPath(absPath) || filesystem.IsSensitivePath(absPath) {
				continue
			}
			info, err := os.Stat(absPath)
			if err != nil || !info.Mode().IsRegular() || info.Size() > commandDigestMaxBytes {
				continue
			}
			raw, err := os.ReadFile(absPath)
			if err != nil {
				continue
			}
			seen[path] = true
			count++
			sum.Write(raw)
		}
	}
	if count == 0 {
		return ""
	}
	return hex.EncodeToString(sum.Sum(nil))
}

func isCommandSeparator(r rune) bool {
	return unicode.IsSpace(r) || strings.ContainsRune(";&|<>()'\"", r)
}

func failureNext(name, execErr string) string {
	if sandboxUnavailable.MatchString(execErr) {
		return "\nnext: the sandbox cannot start on this machine, so nothing ran → tell the user the cause and give the setup command from this error to run in a terminal, then call the same tool again once they confirm; do not edit the script or switch to sandbox: false"
	}
	if name == "run_command" && strings.Contains(execErr, "\n\nnext: ") {
		return ""
	}
	if credentialFailure.MatchString(execErr) {
		return "\nnext: credential missing or rejected → store_secret with the key name from this error, then call the failed tool again"
	}
	if script, ok := strings.CutPrefix(name, configs.SCRIPT_TOOL_PREFIX); ok && !go_pkg_filesystem_reader.IsDir(filepath.Join(filesystem.SystemScriptToolsDir, script)) {
		return fmt.Sprintf("\nnext: the script tool itself failed → fix the cause above with write_tool(mode=patch, name=%q, tag=\"script\" or \"json\"), run test_script on it, then call %s again", script, name)
	}
	return "\nnext: once a different fix works, record it → store_error(outcome=resolved)"
}

func outsideHome(paths []string) []string {
	home, err := filesystem.RealHome()
	if err != nil {
		return slices.Clone(paths)
	}
	var list []string
	for _, one := range paths {
		if !filesystem.IsWithin(home, one) {
			list = append(list, one)
		}
	}
	return list
}

func hookToolStop(state agentsexechook.State, toolName, message string) error {
	if message == "" {
		return msg.New(msg.Denied, "hook "+state.String(), "tool %s stopped", toolName)
	}
	return msg.New(msg.Denied, "hook "+state.String(), "tool %s stopped: %s", toolName, message)
}
