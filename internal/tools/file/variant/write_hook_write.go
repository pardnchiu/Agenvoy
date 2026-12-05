package variant

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	"github.com/pardnchiu/go-pkg/utils/msg"

	agentsexechook "github.com/pardnchiu/agenvoy/internal/agents/exec/hook"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func writeHookWrite(ctx context.Context, e *tooltypes.Executor, name, lang, content string) (string, error) {
	if strings.TrimSpace(content) == "" {
		return "", msg.New(msg.Invalid, "content", "required when mode=write")
	}

	absPath, err := hookPath(name, lang)
	if err != nil {
		return "", err
	}

	change := capture(absPath)
	if err := go_pkg_filesystem.WriteFile(absPath, content, 0644); err != nil {
		return "", msg.Wrap(msg.Internal, "go_pkg_filesystem: WriteFile", absPath, err)
	}
	record(ctx, e, change, content, "write_hook")

	return fmt.Sprintf("created: %s", absPath) + checkHook(ctx, name), nil
}

func checkHook(ctx context.Context, name string) string {
	path, issues := agentsexechook.Validate(ctx, strings.TrimSpace(name))
	if len(issues) == 0 {
		return fmt.Sprintf("\nvalid: %s", path)
	}
	return fmt.Sprintf("\ninvalid: %s\n- %s\nFix every issue with write_hook(mode=patch).", path, strings.Join(issues, "\n- "))
}

func hookPath(name, lang string) (string, error) {
	name = strings.TrimSpace(name)
	if !slices.Contains(agentsexechook.Names(), name) {
		return "", msg.New(msg.Invalid, "name", "unknown hook %q; available: %s", name, strings.Join(agentsexechook.Names(), ", "))
	}
	for _, ext := range []string{".py", ".js"} {
		if path := filepath.Join(filesystem.HooksDir, name+ext); go_pkg_filesystem_reader.IsFile(path) {
			return path, nil
		}
	}
	if strings.TrimSpace(lang) == "js" {
		return filepath.Join(filesystem.HooksDir, name+".js"), nil
	}
	return filepath.Join(filesystem.HooksDir, name+".py"), nil
}
