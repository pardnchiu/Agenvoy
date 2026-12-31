package variant

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	runtimetooladapter "github.com/pardnchiu/agenvoy/internal/runtime/toolAdapter"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func toolTarget(name, tag string, mustExist bool) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || strings.ContainsAny(name, `/\`) || strings.Contains(name, "..") {
		return "", msg.New(msg.Invalid, "name", "invalid tool name: %q", name)
	}

	switch tag {
	case "json", "script":
		dir := filepath.Join(filesystem.ScriptToolsDir, name)
		if mustExist && !go_pkg_filesystem_reader.IsDir(dir) {
			return "", msg.New(msg.NotFound, "tool", "%q does not exist", name)
		}
		target := filepath.Join(dir, "script.py")
		if tag == "json" {
			target = filepath.Join(dir, "tool.json")
		}
		if err := rejectLink(filesystem.ScriptToolsDir, target); err != nil {
			return "", err
		}
		return target, nil
	}
	return "", msg.New(msg.Invalid, "tag", "must be 'json' or 'script', got %q", tag)
}

func writeToolWrite(ctx context.Context, e *tooltypes.Executor, name, tag, content string) (string, error) {
	if strings.TrimSpace(content) == "" {
		return "", msg.New(msg.Invalid, "content", "required when mode=write")
	}

	target, err := toolTarget(name, tag, false)
	if err != nil {
		return "", err
	}

	change := capture(target)
	if err := go_pkg_filesystem.WriteFile(target, content, 0644); err != nil {
		return "", msg.Wrap(msg.Internal, "go_pkg_filesystem: WriteFile", target, err)
	}
	record(ctx, e, change, content, "write_tool")

	return fmt.Sprintf("created: %s", target) + checkToolDir(filepath.Dir(target)), nil
}

func checkToolDir(dir string) string {
	issues := runtimetooladapter.Validate(dir)
	if len(issues) == 0 {
		return fmt.Sprintf("\nvalid: %s", dir)
	}
	return fmt.Sprintf("\ninvalid: %s\n- %s\nFix every issue with write_tool: mode=write for a missing file, mode=patch for the rest.", dir, strings.Join(issues, "\n- "))
}
