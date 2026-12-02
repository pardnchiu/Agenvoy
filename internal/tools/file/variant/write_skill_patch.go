package variant

import (
	"context"
	"fmt"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"

	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
	utilsmsg "github.com/pardnchiu/agenvoy/internal/utils/msg"
)

func writeSkillPatch(ctx context.Context, e *tooltypes.Executor, path, oldString, newString string, replaceAll bool) (string, error) {
	if oldString == "" {
		return "", utilsmsg.New(utilsmsg.Invalid, "old_string", "required when mode=patch")
	}
	if oldString == newString {
		return "", utilsmsg.New(utilsmsg.Invalid, "new_string", "no edit needed")
	}

	absPath, err := skillPath(path)
	if err != nil {
		return "", err
	}

	updated, err := patched(absPath, oldString, newString, replaceAll)
	if err != nil {
		return "", err
	}
	updated, fixes, err := fixSkillFile(absPath, updated)
	if err != nil {
		return "", err
	}

	change := capture(absPath)
	if err := go_pkg_filesystem.WriteFile(absPath, updated, 0644); err != nil {
		return "", utilsmsg.Wrap(utilsmsg.Internal, "go_pkg_filesystem: WriteFile", absPath, err)
	}
	record(ctx, e, change, "", "write_skill")

	return fmt.Sprintf("updated: %s", absPath) + fixes + revokeSkillTrust(e, absPath), nil
}
