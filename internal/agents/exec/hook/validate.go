package hook

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	go_pkg_sandbox "github.com/pardnchiu/go-pkg/sandbox"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
)

var syntaxCheckArgs = map[string][]string{
	"python3": {"-c", "import ast, sys; ast.parse(open(sys.argv[1], encoding='utf-8').read(), sys.argv[1])"},
	"node":    {"--check"},
}

func Validate(ctx context.Context, name string) (string, []string) {
	var issues []string
	base := filepath.Join(filesystem.HooksDir, name)
	if go_pkg_filesystem_reader.IsFile(base+".py") && go_pkg_filesystem_reader.IsFile(base+".js") {
		issues = append(issues, fmt.Sprintf("both %s.py and %s.js exist; only %s.py runs", name, name, name))
	}

	script, ok := Load("")[name]
	if !ok {
		return base, append(issues, fmt.Sprintf("%s.py (or %s.js) not found in %s", name, name, filesystem.HooksDir))
	}

	text, err := go_pkg_filesystem.ReadText(script.Path)
	if err != nil {
		return script.Path, append(issues, fmt.Sprintf("cannot be read: %v", err))
	}
	if strings.TrimSpace(text) == "" {
		return script.Path, append(issues, "script is empty")
	}

	if !strings.Contains(text, "stdin") {
		issues = append(issues, "never reads stdin, so it cannot see the fields its state receives")
	}
	for _, key := range []string{"success", "debug", "error"} {
		if !strings.Contains(text, key) {
			issues = append(issues, fmt.Sprintf(`never mentions %q; the last stdout line must be {"success": 1|0, "debug": "...", "error": "..."}`, key))
		}
	}
	if issue := checkSyntax(ctx, script); issue != "" {
		issues = append(issues, issue)
	}
	return script.Path, issues
}

func checkSyntax(ctx context.Context, script Script) string {
	checkCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	args := append(slices.Clone(syntaxCheckArgs[script.Runtime]), script.Path)
	cmd, err := go_pkg_sandbox.Wrap(checkCtx, script.Runtime, args, filesystem.DownloadDir, &go_pkg_sandbox.Option{Network: go_pkg_sandbox.NetworkDeny})
	if err != nil {
		return fmt.Sprintf("syntax check could not start: %v", err)
	}

	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := go_pkg_sandbox.Run(cmd); err != nil {
		reason := strings.TrimSpace(stderr.String())
		if reason == "" {
			reason = err.Error()
		}
		if i := strings.Index(reason, `File "`+script.Path); i >= 0 {
			reason = reason[i:]
		}
		return "syntax error: " + reason
	}
	return ""
}
