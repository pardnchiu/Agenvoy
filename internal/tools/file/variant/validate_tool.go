package variant

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	runtimetooladapter "github.com/pardnchiu/agenvoy/internal/runtime/toolAdapter"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
	utilsmsg "github.com/pardnchiu/agenvoy/internal/utils/msg"
)

func registValidateTool() {
	toolregister.Regist(toolregister.Def{
		Name:        "validate_tool",
		AlwaysAllow: true,
		Concurrent:  true,
		Description: `Checks one script tool's format without running it (tool.json is valid JSON with only known keys, name is snake_case and equals the directory, description present and at most 1024 characters, parameters is a sound JSON Schema with every required entry in properties, script.py exists) and returns valid or every issue found.
Use after writing or patching tool.json, or for "is this tool valid", "check this tool.json".
Each issue names the field and the rule it breaks (e.g. parameters.required lists "city", which is not in parameters.properties): fix every one yourself from that reason with write_tool(mode=patch), then validate again until it returns valid; no need to ask the user. Once valid, running the script → test_tool.`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"name": map[string]any{
					"type":        "string",
					"description": "Tool directory name in snake_case without the 'script_' prefix, as given to write_tool, e.g. 'ip_geolocation_lookup'.",
				},
			},
			"required": []string{"name"},
		},
		Handler: func(_ context.Context, _ *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Name string `json:"name"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return "", utilsmsg.Wrap(utilsmsg.Invalid, "json: Unmarshal", "", err)
			}

			jsonPath, err := toolTarget(params.Name, "json", true)
			if err != nil {
				return "", err
			}
			dir := filepath.Dir(jsonPath)

			issues := runtimetooladapter.Validate(dir)
			if len(issues) == 0 {
				return fmt.Sprintf("valid: %s", dir), nil
			}
			return fmt.Sprintf("invalid: %s\n- %s\nFix with write_tool(mode=patch), then validate again.", dir, strings.Join(issues, "\n- ")), nil
		},
	})
}
