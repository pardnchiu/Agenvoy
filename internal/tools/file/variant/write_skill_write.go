package variant

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/filesystem/skill"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func writeSkillSrite(ctx context.Context, e *tooltypes.Executor, path, content string) (string, error) {
	if strings.TrimSpace(content) == "" {
		return "", msg.New(msg.Invalid, "content", "required when mode=write")
	}

	absPath, err := skillPath(path)
	if err != nil {
		return "", err
	}

	change := capture(absPath)
	if err := go_pkg_filesystem.WriteFile(absPath, content, 0644); err != nil {
		return "", msg.Wrap(msg.Internal, "go_pkg_filesystem: WriteFile", absPath, err)
	}
	record(ctx, e, change, content, "write_skill")

	return fmt.Sprintf("created: %s", absPath) + checkSkillFile(absPath, content) + revokeSkillTrust(e, absPath), nil
}

func checkSkillFile(absPath, content string) string {
	if filepath.Base(absPath) != "SKILL.md" {
		return ""
	}
	issues := skill.Validate(content, filepath.Base(filepath.Dir(absPath)))
	if len(issues) == 0 {
		return fmt.Sprintf("\nvalid: %s", absPath)
	}
	return fmt.Sprintf("\ninvalid: %s\n- %s\nFix every issue with write_skill(mode=patch).", absPath, strings.Join(issues, "\n- "))
}

func skillPath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", msg.New(msg.Invalid, "path", "required")
	}
	absPath := filepath.Clean(filepath.Join(filesystem.SkillsDir, path))
	if !strings.HasPrefix(absPath, filesystem.SkillsDir+string(filepath.Separator)) {
		return "", msg.New(msg.Denied, "path", "must stay within skills dir")
	}
	return skillDiskPath(absPath), nil
}

func skillDiskPath(absPath string) string {
	sep := string(filepath.Separator)
	parts := strings.Split(strings.TrimPrefix(absPath, filesystem.SkillsDir+sep), sep)
	last := len(parts) - 1
	dir := filesystem.SkillsDir
	for _, part := range parts[:last] {
		dir = filepath.Join(dir, diskName(dir, part))
	}
	return filepath.Join(dir, parts[last])
}

func diskName(dir, name string) string {
	target, err := os.Lstat(filepath.Join(dir, name))
	if err != nil {
		return name
	}
	entries, err := os.ReadDir(dir)
	if err != nil || slices.ContainsFunc(entries, func(entry os.DirEntry) bool { return entry.Name() == name }) {
		return name
	}
	for _, entry := range entries {
		if info, err := entry.Info(); err == nil && os.SameFile(info, target) {
			return entry.Name()
		}
	}
	return name
}
