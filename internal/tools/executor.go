package tools

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"sort"
	"time"

	go_llm_router "github.com/pardnchiu/go-llm-router/core"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/runtime"
	runtimetooladapter "github.com/pardnchiu/agenvoy/internal/runtime/toolAdapter"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
	utilsmsg "github.com/pardnchiu/agenvoy/internal/utils/msg"
)

func NewExecutor(workPath, sessionID string, scanner *runtime.SkillScanner) (*tooltypes.Executor, error) {
	var tools []go_llm_router.Tool
	if err := json.Unmarshal(toolregister.JSON(), &tools); err != nil {
		return nil, utilsmsg.Wrap(utilsmsg.Internal, "json.Unmarshal", "", err)
	}

	warnLegacyAPITools()

	scriptToolbox := runtimetooladapter.New(configs.SCRIPT_TOOL_PREFIX)
	if err := scriptToolbox.Scan(filesystem.ScriptToolsDir); err != nil {
		slog.Warn("runtimetooladapter.Translator.Scan",
			slog.String("dir", filesystem.ScriptToolsDir),
			slog.String("error", err.Error()))
	}

	extScriptToolbox := runtimetooladapter.New("ext_")
	if err := extScriptToolbox.Scan(filesystem.ExtensionScriptToolsDir); err != nil {
		slog.Warn("runtimetooladapter.Translator.Scan",
			slog.String("dir", filesystem.ExtensionScriptToolsDir),
			slog.String("error", err.Error()))
	}

	for _, tb := range []*runtimetooladapter.Translator{scriptToolbox, extScriptToolbox} {
		for _, tool := range tb.GetTools() {
			raw, err := json.Marshal(tool)
			if err != nil {
				continue
			}
			var t go_llm_router.Tool
			if err := json.Unmarshal(raw, &t); err != nil {
				continue
			}
			tools = append(tools, t)
		}
		for _, name := range tb.AlwaysAllowNames() {
			toolregister.MarkAlwaysAllow(name)
		}
		for _, name := range tb.ConcurrentNames() {
			toolregister.MarkConcurrent(name)
		}
		for name, timeoutSec := range tb.Timeouts() {
			toolregister.MarkTimeout(name, time.Duration(timeoutSec)*time.Second)
		}
	}

	// * order fixed, for cache hit
	sort.Slice(tools, func(i, j int) bool {
		return tools[i].Function.Name < tools[j].Function.Name
	})

	initial := make([]go_llm_router.Tool, 0, len(tools))
	unmarkedTools := make(map[string]bool)
	for _, tool := range tools {
		name := tool.Function.Name
		if slices.Contains(configs.PRELOAD_TOOLS, name) {
			initial = append(initial, tool)
			continue
		}
		unmarkedTools[name] = true
	}

	return &tooltypes.Executor{
		WorkDir:          workPath,
		SessionID:        sessionID,
		Tools:            initial,
		AllTools:         tools,
		UnmarkedTools:    unmarkedTools,
		ScriptToolbox:    scriptToolbox,
		ExtScriptToolbox: extScriptToolbox,
		SkillScanner:     scanner,
	}, nil
}

func normalizeArgs(args json.RawMessage) json.RawMessage {
	var dic map[string]any
	if err := json.Unmarshal(args, &dic); err != nil {
		return args
	}
	for k, v := range dic {
		if s, ok := v.(string); ok {
			var unquoted string
			if err := json.Unmarshal([]byte(`"`+s+`"`), &unquoted); err == nil {
				dic[k] = unquoted
			}
		}
	}
	if raw, err := json.Marshal(dic); err == nil {
		return raw
	}
	return args
}

func Execute(ctx context.Context, e *tooltypes.Executor, name string, args json.RawMessage) (string, error) {
	args = normalizeArgs(args)

	e.ToolsMu.Lock()
	unmarked := e.UnmarkedTools[name]
	e.ToolsMu.Unlock()
	if unmarked {
		activateArgs, _ := json.Marshal(map[string]any{"mode": "search", "names": []string{name}})
		if _, err := toolregister.Dispatch(ctx, e, "find_tools", activateArgs); err != nil {
			slog.Warn("tool schema marking failed",
				slog.String("name", name),
				slog.String("error", err.Error()))
		}
		e.ToolsMu.Lock()
		delete(e.UnmarkedTools, name)
		e.ToolsMu.Unlock()
	}

	return toolregister.Dispatch(ctx, e, name, args)
}
