package boundary

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
)

type outputTool struct {
	ignoresWorkDir bool
}

var OUTPUT_TOOLS = map[string]outputTool{
	"download_file":  {ignoresWorkDir: true},
	"generate_image": {},
	"generate_audio": {},
}

func outputPaths(toolName, toolArgs string) []string {
	if _, ok := OUTPUT_TOOLS[toolName]; !ok {
		return nil
	}
	var p struct {
		OutputFile string `json:"output_file"`
	}
	if json.Unmarshal([]byte(toolArgs), &p) != nil || strings.TrimSpace(p.OutputFile) == "" {
		return nil
	}
	return []string{p.OutputFile}
}

func targetBase(toolName, workDir string) string {
	if tool, ok := OUTPUT_TOOLS[toolName]; ok && (tool.ignoresWorkDir || strings.TrimSpace(workDir) == "") {
		return filesystem.OutputDir()
	}
	return BaseDir(workDir)
}

func isInOutputDir(toolName, workDir, path, absPath string) bool {
	path = strings.TrimSpace(path)
	if filepath.IsAbs(path) || strings.HasPrefix(path, "~") || filesystem.IsSensitivePath(absPath) {
		return false
	}
	if _, ok := OUTPUT_TOOLS[toolName]; !ok {
		return false
	}
	dir := filesystem.OutputDir()
	if targetBase(toolName, workDir) != dir {
		return false
	}
	real, err := go_pkg_filesystem.RealPath(dir)
	return err == nil && filesystem.IsWithin(real, absPath)
}

func ResolveOutput(sessionID, workDir, toolName, path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", nil
	}
	base := targetBase(toolName, workDir)
	if abs, err := resolveRaw(base, path); err == nil && isInOutputDir(toolName, workDir, path, abs) {
		return abs, CheckWrite(abs)
	}
	return ResolveWrite(sessionID, base, path)
}

func GeneratedPath(approved, prefix, ext string) (string, error) {
	if approved == "" {
		path := filepath.Join(filesystem.OutputDir(), prefix+"-"+time.Now().Format("20060102-150405")+ext)
		return path, CheckWrite(path)
	}
	path := strings.TrimSuffix(approved, filepath.Ext(approved)) + ext
	if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
		return "", msg.New(msg.Denied, "output_file", "the result is %s, and %s is a symlink that was not approved; use another file name", ext, path)
	}
	return path, CheckWrite(path)
}
