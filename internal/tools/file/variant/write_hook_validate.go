package variant

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/pardnchiu/go-pkg/utils/msg"

	agentsexechook "github.com/pardnchiu/agenvoy/internal/agents/exec/hook"
)

func writeHookValidate(ctx context.Context, name string) (string, error) {
	name = strings.TrimSpace(name)
	if !slices.Contains(agentsexechook.Names(), name) {
		return "", msg.New(msg.Invalid, "name", "unknown hook %q; available: %s", name, strings.Join(agentsexechook.Names(), ", "))
	}

	path, issues := agentsexechook.Validate(ctx, name)
	if len(issues) == 0 {
		return fmt.Sprintf("valid: %s", path), nil
	}
	return fmt.Sprintf("invalid: %s\n- %s\nFix with write_hook (mode=write when none is installed, otherwise mode=patch), then write_hook(mode=validate) again.", path, strings.Join(issues, "\n- ")), nil
}
