package boundary

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"sync"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	utilsmsg "github.com/pardnchiu/agenvoy/internal/utils/msg"
)

type pathSet struct {
	mu    sync.Mutex
	paths map[string]struct{}
}

var cache sync.Map

func get(sessionID string) *pathSet {
	if v, ok := cache.Load(sessionID); ok {
		return v.(*pathSet)
	}
	ps := &pathSet{paths: map[string]struct{}{}}
	actual, _ := cache.LoadOrStore(sessionID, ps)
	return actual.(*pathSet)
}

func Grant(sessionID string, list ...string) {
	if len(list) == 0 {
		return
	}
	ps := get(sessionID)
	ps.mu.Lock()
	defer ps.mu.Unlock()
	for _, one := range list {
		one = filepath.Clean(strings.TrimSpace(one))
		if one == "" || one == "." || one == string(filepath.Separator) {
			continue
		}
		ps.paths[one] = struct{}{}
	}
}

func Revoke(sessionID string) {
	cache.Delete(sessionID)
}

func isGranted(sessionID, absPath string) bool {
	v, ok := cache.Load(sessionID)
	if !ok {
		return false
	}
	ps := v.(*pathSet)
	ps.mu.Lock()
	defer ps.mu.Unlock()
	_, hit := ps.paths[filepath.Clean(absPath)]
	return hit
}

func resolveRaw(baseDir, path string) (string, error) {
	abs := go_pkg_utils.AbsPath(baseDir, path)
	if abs == "" {
		return "", utilsmsg.New(utilsmsg.Invalid, "path", "empty with no base directory")
	}
	return go_pkg_filesystem.RealPath(abs)
}

func deniedErr(absPath string) error {
	return utilsmsg.New(utilsmsg.Denied, "path", "%s is on denied_path and is permanently off limits for both reads and writes; it cannot be approved and retrying the same path fails the same way", absPath)
}

func readOnlyErr(absPath string) error {
	return utilsmsg.New(utilsmsg.Denied, "path", "%s is read-only: it can be read but never written, moved or removed; it cannot be approved and retrying the same path fails the same way", absPath)
}

func ResolveWriteIn(sessionID, workDir, path string) (string, error) {
	return ResolveWrite(sessionID, BaseDir(workDir), path)
}

func ResolveWrite(sessionID, baseDir, path string) (string, error) {
	abs, err := Resolve(sessionID, baseDir, strings.TrimSpace(path))
	if err != nil {
		return "", err
	}
	if abs == "" {
		return "", utilsmsg.New(utilsmsg.Invalid, "path", "required")
	}
	if err := CheckWrite(abs); err != nil {
		return "", err
	}
	return abs, nil
}

func CheckWrite(absPath string) error {
	list := []string{absPath}
	if real, err := go_pkg_filesystem.RealPath(absPath); err == nil {
		list = append(list, real)
	} else if dir, err := go_pkg_filesystem.RealPath(filepath.Dir(absPath)); err == nil {
		list = append(list, filepath.Join(dir, filepath.Base(absPath)))
	}
	for _, one := range list {
		if filesystem.IsDeniedPath(one) {
			return deniedErr(one)
		}
		if filesystem.IsReadOnlyPath(one) {
			return readOnlyErr(one)
		}
	}
	return nil
}

func ResolveIn(sessionID, workDir, path string) (string, error) {
	absPath, err := Resolve(sessionID, BaseDir(workDir), strings.TrimSpace(path))
	if err != nil {
		return "", err
	}
	if absPath == "" {
		return "", utilsmsg.New(utilsmsg.Invalid, "path", "required")
	}
	return absPath, nil
}

func Resolve(sessionID, baseDir, path string) (string, error) {
	abs, homeErr := go_pkg_filesystem.AbsPath(baseDir, path, go_pkg_filesystem.AbsPathOption{HomeOnly: true})
	if homeErr == nil && filesystem.IsDeniedPath(abs) {
		return "", deniedErr(abs)
	}
	if homeErr == nil && !filesystem.IsSensitivePath(abs) {
		return abs, nil
	}

	restricted, rawErr := resolveRaw(baseDir, path)
	if rawErr != nil {
		if homeErr != nil {
			return "", homeErr
		}
		return "", rawErr
	}
	if filesystem.IsDeniedPath(restricted) {
		return "", deniedErr(restricted)
	}
	if isGranted(sessionID, restricted) {
		return restricted, nil
	}
	if homeErr != nil {
		return "", utilsmsg.New(utilsmsg.Denied, "path", "%w; the user was not asked or did not approve this path, so retrying the same path fails the same way", homeErr)
	}
	return "", utilsmsg.New(utilsmsg.Denied, "path", "%s holds credentials or key material; the user was not asked or did not approve this path, so retrying the same path fails the same way", restricted)
}

// NOTE: 針對唯讀的放行
func ResolveRead(sessionID, baseDir, path string) (string, error) {
	if abs, err := resolveRaw(baseDir, path); err == nil && filesystem.IsReadablePath(abs) {
		return abs, nil
	}
	return Resolve(sessionID, baseDir, path)
}

func Restricted(sessionID, workDir, toolName, toolArgs string) []string {
	list := rawPaths(toolName, toolArgs)
	if len(list) == 0 {
		return nil
	}

	base := BaseDir(workDir)
	seen := map[string]bool{}
	var out []string
	for _, one := range list {
		one = strings.TrimSpace(one)
		if one == "" {
			continue
		}
		abs, err := resolveRaw(base, one)
		if err != nil {
			continue
		}
		if _, homeErr := go_pkg_filesystem.AbsPath(base, one, go_pkg_filesystem.AbsPathOption{HomeOnly: true}); homeErr == nil && !filesystem.IsSensitivePath(abs) {
			continue
		}
		if seen[abs] || filesystem.IsDeniedPath(abs) || isGranted(sessionID, abs) {
			continue
		}
		if (toolName == "read_files" || toolName == "find_files") && filesystem.IsReadablePath(abs) {
			continue
		}

		seen[abs] = true
		out = append(out, abs)
	}
	return out
}

func WriteBinds(sessionID, baseDir string, list []string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	for _, one := range list {
		one = strings.TrimSpace(one)
		if one == "" {
			continue
		}
		if !filepath.IsAbs(one) && !strings.HasPrefix(one, "~") {
			return nil, utilsmsg.New(utilsmsg.Invalid, "write_paths", "needs absolute paths, got %q", one)
		}
		if home, err := go_pkg_filesystem.AbsPath(baseDir, one, go_pkg_filesystem.AbsPathOption{HomeOnly: true}); err == nil {
			if filesystem.IsDeniedPath(home) {
				return nil, deniedErr(home)
			}
			if filesystem.IsReadOnlyPath(home) {
				return nil, readOnlyErr(home)
			}
			continue
		}

		abs, err := resolveRaw(baseDir, one)
		if err != nil {
			return nil, utilsmsg.New(utilsmsg.Invalid, "write_paths", "%q: %w", one, err)
		}
		if filesystem.IsDeniedPath(abs) {
			return nil, deniedErr(abs)
		}
		if filesystem.IsReadOnlyPath(abs) {
			return nil, readOnlyErr(abs)
		}
		if !isGranted(sessionID, abs) {
			return nil, utilsmsg.New(utilsmsg.Denied, "write_paths", "write path %s was not approved — it has to be approved in this call's prompt; retrying without that changes nothing", abs)
		}
		if seen[abs] {
			continue
		}
		seen[abs] = true
		out = append(out, abs)
	}
	return out, nil
}

func BaseDir(workDir string) string {
	if strings.TrimSpace(workDir) == "" {
		return filesystem.DownloadDir
	}
	return workDir
}

func rawPaths(toolName, toolArgs string) []string {
	switch toolName {
	case "read_files":
		var p struct {
			Files []struct {
				Path string `json:"path"`
			} `json:"files"`
		}
		if json.Unmarshal([]byte(toolArgs), &p) != nil {
			return nil
		}
		out := make([]string, 0, len(p.Files))
		for _, f := range p.Files {
			out = append(out, f.Path)
		}
		return out

	case "open_file":
		var p struct {
			Path string `json:"path"`
		}
		if json.Unmarshal([]byte(toolArgs), &p) != nil {
			return nil
		}
		return []string{p.Path}

	case "validate_skill":
		var p struct {
			Path string `json:"path"`
		}
		if json.Unmarshal([]byte(toolArgs), &p) != nil {
			return nil
		}
		if path := strings.TrimSpace(p.Path); filepath.IsAbs(path) || strings.HasPrefix(path, "~") {
			return []string{path}
		}
		return nil

	case "write_file", "restore_file":
		var p struct {
			Filename string `json:"filename"`
		}
		if json.Unmarshal([]byte(toolArgs), &p) != nil {
			return nil
		}
		return []string{p.Filename}

	case "find_files":
		var p struct {
			Queries []struct {
				Dir string `json:"dir"`
			} `json:"queries"`
		}
		if json.Unmarshal([]byte(toolArgs), &p) != nil {
			return nil
		}
		out := make([]string, 0, len(p.Queries))
		for _, q := range p.Queries {
			out = append(out, q.Dir)
		}
		return out

	case "file_history":
		var p struct {
			Path  string   `json:"path"`
			Paths []string `json:"paths"`
		}
		if json.Unmarshal([]byte(toolArgs), &p) != nil {
			return nil
		}
		return append([]string{p.Path}, p.Paths...)

	case "run_command", "background_command":
		var p struct {
			Argv       []string `json:"argv"`
			WritePaths []string `json:"write_paths"`
		}
		if json.Unmarshal([]byte(toolArgs), &p) != nil {
			return nil
		}
		return append(p.WritePaths, RemoveTargets(p.Argv)...)

	// NOTE: multipart 上傳要路徑檢查檔案路徑
	case "http_request":
		var p struct {
			ContentType string `json:"content_type"`
			Body        struct {
				Files []struct {
					Path string `json:"path"`
				} `json:"files"`
			} `json:"body"`
		}
		if json.Unmarshal([]byte(toolArgs), &p) != nil || p.ContentType != "multipart" {
			return nil
		}

		out := make([]string, 0, len(p.Body.Files))
		for _, f := range p.Body.Files {
			out = append(out, f.Path)
		}
		return out

	}
	return nil
}

func RemoveTargets(argv []string) []string {
	if len(argv) < 2 || filepath.Base(argv[0]) != "rm" {
		return nil
	}
	var list []string
	for _, one := range argv[1:] {
		if !strings.HasPrefix(one, "-") {
			list = append(list, one)
		}
	}
	return list
}
