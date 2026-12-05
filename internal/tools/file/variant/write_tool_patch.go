package variant

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/pardnchiu/go-pkg/utils/msg"

	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
)

func writeToolPatch(ctx context.Context, e *tooltypes.Executor, name, tag, oldString, newString string, replaceAll bool) (string, error) {
	if oldString == "" {
		return "", msg.New(msg.Invalid, "old_string", "required when mode=patch")
	}
	if oldString == newString {
		return "", msg.New(msg.Invalid, "new_string", "no edit needed")
	}

	target, err := toolTarget(name, tag, true)
	if err != nil {
		return "", err
	}

	change := capture(target)
	if err := patch(target, oldString, newString, replaceAll); err != nil {
		return "", err
	}
	record(ctx, e, change, "", "write_tool")

	return fmt.Sprintf("updated: %s", target) + checkToolDir(filepath.Dir(target)), nil
}
