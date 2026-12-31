package variant

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
	if err := rejectLink(filesystem.SkillsDir, absPath); err != nil {
		return "", err
	}
	return skillDiskPath(absPath), nil
}

func rejectLink(root, absPath string) error {
	rel, err := filepath.Rel(root, absPath)
	if err != nil {
		return msg.Wrap(msg.Internal, "filepath: Rel", absPath, err)
	}
	dir := root
	for part := range strings.SplitSeq(rel, string(filepath.Separator)) {
		dir = filepath.Join(dir, part)
		info, err := os.Lstat(dir)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return msg.Wrap(msg.Internal, "os: Lstat", dir, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return msg.New(msg.Denied, "path", "%s is a symlink and writes never follow one; write to a regular file or folder instead", dir)
		}
	}
	return nil
}

func skillDiskPath(absPath string) string {
	sep := string(filepath.Separator)
	parts := strings.Split(strings.TrimPrefix(absPath, filesystem.SkillsDir+sep), sep)
	last := len(parts) - 1
	dir := filesystem.SkillsDir
	for _, part := range parts[:last] {
		dir = filepath.Join(dir, filesystem.DiskName(dir, part))
	}
	return filepath.Join(dir, parts[last])
}
