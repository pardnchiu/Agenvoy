package variant

import (
	"fmt"
	"path/filepath"
	"strings"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/filesystem/skill"
	"github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func writeSkillValidate(e *tooltypes.Executor, path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", msg.New(msg.Invalid, "path", "required")
	}

	var sessionID, workDir string
	if e != nil {
		sessionID, workDir = e.SessionID, e.WorkDir
	}

	var dir string
	if filepath.IsAbs(path) || strings.HasPrefix(path, "~") {
		resolved, err := boundary.ResolveRead(sessionID, boundary.BaseDir(workDir), path)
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
		return "", msg.New(msg.NotFound, "SKILL.md", "%s", skillFile)
	}
	content, err := go_pkg_filesystem.ReadText(skillFile)
	if err != nil {
		return "", msg.Wrap(msg.Internal, "go_pkg_filesystem: ReadText", skillFile, err)
	}

	issues := skill.Validate(content, filepath.Base(dir))
	if len(issues) == 0 {
		return fmt.Sprintf("valid: %s", skillFile), nil
	}
	fix := "write_skill(mode=patch)"
	if !strings.HasPrefix(dir, filesystem.SkillsDir+string(filepath.Separator)) {
		fix = "write_file"
	}
	return fmt.Sprintf("invalid: %s\n- %s\nFix with %s, then write_skill(mode=validate) again.", skillFile, strings.Join(issues, "\n- "), fix), nil
}
