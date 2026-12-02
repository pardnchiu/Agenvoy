package variant

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/filesystem/skill"
	"github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
	utilsmsg "github.com/pardnchiu/agenvoy/internal/utils/msg"
)

func registValidateSkill() {
	toolregister.Regist(toolregister.Def{
		Name:        "validate_skill",
		AlwaysAllow: true,
		Concurrent:  true,
		Description: `Checks one skill directory's SKILL.md frontmatter (name format and match with the directory, description presence and length, no keys besides name and description) and returns valid or every issue found.
Use after creating or restructuring a skill, or for "is this skill valid", "check this SKILL.md".
Each issue names the field and the rule it breaks (e.g. name "My_Skill" must be hyphen-case): fix every one yourself from that reason with write_skill (write_file outside the Agenvoy skills directory), then validate again until it returns valid; no need to ask the user.`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path": map[string]any{
					"type":        "string",
					"description": "The skill directory (or its SKILL.md): relative to the Agenvoy skills directory, e.g. 'my-skill', 'scheduler/tsmc-stock-watch-a3f9b2c1'; or an absolute / ~ path for another location, e.g. '~/.claude/skills/my-skill'.",
				},
			},
			"required": []string{"path"},
		},
		Handler: func(_ context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Path string `json:"path"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return "", utilsmsg.Wrap(utilsmsg.Invalid, "json: Unmarshal", "", err)
			}

			path := strings.TrimSpace(params.Path)
			if path == "" {
				return "", utilsmsg.New(utilsmsg.Invalid, "path", "required")
			}

			var dir string
			if filepath.IsAbs(path) || strings.HasPrefix(path, "~") {
				resolved, err := boundary.ResolveRead(e.SessionID, boundary.BaseDir(e.WorkDir), path)
				if err != nil {
					return "", err
				}
				dir = resolved
			} else {
				resolved, err := skillPath(path)
				if err != nil {
					return "", err
				}
				dir = resolved
			}
			if filepath.Base(dir) == "SKILL.md" {
				dir = filepath.Dir(dir)
			}

			skillFile := filepath.Join(dir, "SKILL.md")
			if !go_pkg_filesystem_reader.IsFile(skillFile) {
				return "", utilsmsg.New(utilsmsg.NotFound, "SKILL.md", "%s", skillFile)
			}
			content, err := go_pkg_filesystem.ReadText(skillFile)
			if err != nil {
				return "", utilsmsg.Wrap(utilsmsg.Internal, "go_pkg_filesystem: ReadText", skillFile, err)
			}

			issues := skill.Validate(content, filepath.Base(dir))
			if len(issues) == 0 {
				return fmt.Sprintf("valid: %s", skillFile), nil
			}
			fix := "write_skill"
			if !strings.HasPrefix(dir, filesystem.SkillsDir+string(filepath.Separator)) {
				fix = "write_file"
			}
			return fmt.Sprintf("invalid: %s\n- %s\nFix with %s, then validate again.", skillFile, strings.Join(issues, "\n- "), fix), nil
		},
	})
}
