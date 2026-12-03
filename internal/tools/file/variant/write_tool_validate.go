package variant

import (
	"fmt"
	"path/filepath"
	"strings"

	runtimetooladapter "github.com/pardnchiu/agenvoy/internal/runtime/toolAdapter"
)

func writeToolValidate(name string) (string, error) {
	jsonPath, err := toolTarget(name, "json", true)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(jsonPath)

	issues := runtimetooladapter.Validate(dir)
	if len(issues) == 0 {
		return fmt.Sprintf("valid: %s", dir), nil
	}
	return fmt.Sprintf("invalid: %s\n- %s\nFix with write_tool(mode=patch), then write_tool(mode=validate) again.", dir, strings.Join(issues, "\n- ")), nil
}
