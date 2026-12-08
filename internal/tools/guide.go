package tools

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/session/config"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

var topicNames = []string{"tool_generate", "tool_error", "web_search", "market_analysis", "targeted_read", "ask_user", "subagent_dispatch", "write_todo", "html_render", "office", "figure", "hook_generate", "skill_generate", "cron_generate"}

var topicGuides = map[string]string{
	"tool_generate":     configs.GuideToolGenerate,
	"tool_error":        configs.GuideToolError,
	"web_search":        configs.GuideWebSearch,
	"market_analysis":   configs.GuideMarketAnalysis,
	"targeted_read":     configs.GuideTargetedRead,
	"ask_user":          configs.GuideAskUser,
	"subagent_dispatch": configs.GuideSubagentDispatch,
	"write_todo":        configs.GuideWriteTodo,
	"html_render":       configs.GuideHtmlRender,
	"office":            configs.GuideOffice,
	"figure":            configs.GuideFigure,
	"hook_generate":     configs.GuideHookGenerate,
	"skill_generate":    configs.GuideSkillGenerate,
	"cron_generate":     configs.GuideCronGenerate,
}

func registReasoningGuide() {
	toolregister.Regist(toolregister.Def{
		Name:        "read_guides",
		AlwaysAllow: true,
		Concurrent:  true,
		Description: `Returns the full rules for the topics below; call before acting on any match, with every matching topic in one call:
- tool_error: the same tool call failed again, or a failure whose message does not show the fix — before the next attempt. A command that ran and exited non-zero with readable output is a result to act on, not a tool failure.
- tool_generate: live external data (weather, FX, stock, geocoding, translation...) no script_*/ext_* covers, or the one found fails — before read_public_apis, http_request or write_tool.
- web_search: non-smalltalk info query (people, orgs, facts, current events, prices).
- market_analysis: stock / ETF / market analysis or an entry decision.
- targeted_read: a file question needing only some symbols, sections or keywords.
- ask_user: missing target, vague scope or spec, ambiguous time, scheduling without content, more than one fitting tool.
- subagent_dispatch: one lookup across 3+ entities, one question needing 2+ independently searched source classes, a discovered set needing per-entity work, or a named session ("call X") — before invoke_subagent(mode=invoke).
- write_todo: analysis that gathers data across several sources or rounds before concluding, or an active Skill that spells out multiple steps — before the first tool call; direct work (fix, edit, build, run commands) never opens one.
- html_render: an HTML deliverable, before writing any markup.
- office: creating or modifying .docx / .xlsx / .pptx, before writing the file.
- figure: an answer that carries a chart, flowchart, diagram or formula, before writing it.
- hook_generate: the user wants something checked, blocked or reported automatically on every task (before sending input, around tool calls, after ask_user, when a task ends or is canceled), before the first write_hook.
- skill_generate: creating a new skill or restructuring one (frontmatter, scripts, references), before the first write_skill.
- cron_generate: something to run later or repeatedly (in X minutes, at a time, tomorrow, every day, remind me), together with skill_generate, before any write_schedule or write_skill call.`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"topics": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string", "enum": topicNames},
					"minItems":    1,
					"description": "Every topic that matches this turn, all in one call, e.g. ['web_search', 'write_todo'].",
				},
			},
			"required": []string{"topics"},
		},
		Handler: func(_ context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Topics []string `json:"topics"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
			}

			selection := ""
			guides := make([]string, 0, len(params.Topics))
			seen := make(map[string]bool, len(params.Topics))
			for _, one := range params.Topics {
				topic := strings.TrimSpace(one)
				if topic == "" || seen[topic] {
					continue
				}
				guide, ok := topicGuides[topic]
				if !ok {
					return "", msg.New(msg.Invalid, "topics", "unknown topic %q; available: %s", topic, strings.Join(topicNames, ", "))
				}
				if topic == "subagent_dispatch" && e != nil && e.ExcludeTools["invoke_subagent"] {
					seen[topic] = true
					guides = append(guides, "## "+topic+"\n\nThis session cannot dispatch: invoke_subagent is unavailable here. Run every lookup yourself with the tools you have, batching independent calls in one response.")
					continue
				}
				if topic == "ask_user" && e != nil && e.ExcludeTools["ask_user"] {
					seen[topic] = true
					guides = append(guides, "## "+topic+"\n\nThis session has no user to ask: ask_user is unavailable here. Pick the most reasonable reading, proceed, and state the assumption in the reply.")
					continue
				}
				if strings.Contains(guide, "{{.ModelSelection}}") {
					if selection == "" {
						selection = config.SelectionPrompt(&config.Config{}, true)
						if cfg, err := config.Load(); err == nil {
							selection = config.SelectionPrompt(cfg, true)
						}
					}
					guide = strings.ReplaceAll(guide, "{{.ModelSelection}}", selection)
				}
				guide = strings.NewReplacer(
					"{{.MaxLegs}}", strconv.Itoa(min(configs.MAX_CONCURRENT_TOOLS, configs.MAX_CONCURRENT_SUBAGENTS)),
					"{{.MaxBackground}}", strconv.Itoa(configs.MAX_BACKGROUND_TASKS),
					"{{.BackgroundMin}}", strconv.Itoa(configs.BACKGROUND_THRESHOLD_MIN),
				).Replace(guide)
				seen[topic] = true
				guides = append(guides, "## "+topic+"\n\n"+strings.TrimSpace(guide))
			}
			if len(guides) == 0 {
				return "", msg.New(msg.Invalid, "topics", "required; available: %s", strings.Join(topicNames, ", "))
			}
			return strings.Join(guides, "\n\n"), nil
		},
	})
}
