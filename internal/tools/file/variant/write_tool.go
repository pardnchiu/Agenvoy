package variant

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func registEditTool() {
	toolregister.Regist(toolregister.Def{
		Name: "write_tool",
		Description: `Edits a script tool's files (tool.json schema, script.py runtime): create or overwrite one (write), replace a string inside one (patch), trash the whole tool (remove), or check its format without running it (validate); returns the affected path, or valid / every issue found.
Use for "build a tool for this", "fix this tool", "this tool is broken", "delete that tool", "is this tool valid", "check this tool.json", and for patch_tool / remove_tool.
Finding an existing tool → find_tools; building a new tool → reasoning_guide(topics=['tool_generate']) first; after writing tool.json and script.py, check it with mode=validate then test_script on script.py before calling it; skill files → write_skill; hooks → write_hook; any other file → write_file.`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"mode": map[string]any{
					"type":        "string",
					"enum":        []string{"write", "patch", "remove", "validate"},
					"description": "write: a first version or a full replacement of one file. patch: fixing an existing tool, e.g. after test_script failed or validate listed issues. remove: moves the whole tool directory to .Trash. validate: after writing or patching tool.json, checks tool.json is valid JSON with only known keys, name is snake_case and equals the directory, description is present and at most 1024 characters, parameters is a sound JSON Schema with every required entry in properties, and script.py exists; each issue names the field and the rule it breaks (e.g. parameters.required lists \"city\", which is not in parameters.properties), so fix every one yourself with patch and validate again until valid, without asking the user. Omitted: content → write, old_string → patch; remove and validate are never inferred.",
				},
				"name": map[string]any{
					"type":        "string",
					"description": "Tool directory name in snake_case without the 'script_' prefix the runtime adds, e.g. 'ip_geolocation_lookup'. patch, remove and validate need an existing tool.",
				},
				"tag": map[string]any{
					"type":        "string",
					"enum":        []string{"json", "script"},
					"description": "Required for write and patch: which file. json: tool.json (schema). script: script.py (runtime). One file per call, so a new tool takes two writes.",
				},
				"content": map[string]any{
					"type":        "string",
					"description": "mode=write: the complete file content, not a diff.",
				},
				"old_string": map[string]any{
					"type":        "string",
					"description": "mode=patch: exact string to replace. Without replace_all only its first occurrence changes, so include enough surrounding text to make it unique.",
				},
				"new_string": map[string]any{
					"type":        "string",
					"description": "mode=patch: replacement string; empty deletes old_string.",
				},
				"replace_all": map[string]any{
					"type":        "boolean",
					"description": "mode=patch: replace every occurrence instead of only the first.",
					"default":     false,
				},
			},
			"required": []string{"name"},
		},
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Mode       string `json:"mode"`
				Name       string `json:"name"`
				Tag        string `json:"tag"`
				Content    string `json:"content"`
				OldString  string `json:"old_string"`
				NewString  string `json:"new_string"`
				ReplaceAll bool   `json:"replace_all"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
			}

			mode := strings.ToLower(strings.TrimSpace(params.Mode))
			if mode == "" {
				switch {
				case params.Content != "":
					mode = "write"
				case params.OldString != "":
					mode = "patch"
				default:
					return "", msg.New(msg.Invalid, "mode", "required; available: write, patch, remove, validate")
				}
			}

			switch mode {
			case "write":
				return writeToolWrite(ctx, e, params.Name, params.Tag, params.Content)
			case "patch":
				return writeToolPatch(ctx, e, params.Name, params.Tag, params.OldString, params.NewString, params.ReplaceAll)
			case "remove":
				return writeToolRemove(ctx, e, params.Name)
			case "validate":
				return writeToolValidate(params.Name)
			}
			return "", msg.New(msg.Invalid, "mode", "unknown %q; available: write, patch, remove, validate", mode)
		},
	})
}
