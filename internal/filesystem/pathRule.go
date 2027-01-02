package filesystem

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	"github.com/pardnchiu/go-pkg/utils/msg"
)

func withRealPath(absPath string) []string {
	absPath = strings.TrimSpace(absPath)
	if absPath == "" {
		return nil
	}
	absPath = filepath.Clean(absPath)
	if !filepath.IsAbs(absPath) {
		return []string{absPath}
	}
	if real, err := go_pkg_filesystem.RealPath(absPath); err == nil && real != absPath {
		return []string{absPath, real}
	}
	return []string{absPath}
}

func IsDeniedPath(absPath string) bool {
	return slices.ContainsFunc(withRealPath(absPath), func(path string) bool {
		return slices.ContainsFunc(DeniedPath, func(root string) bool {
			return IsWithin(root, path)
		})
	})
}

func IsReadOnlyPath(absPath string) bool {
	return slices.ContainsFunc(withRealPath(absPath), func(path string) bool {
		deepest := func(list []string) int {
			depth := -1
			for _, one := range list {
				if IsWithin(one, path) {
					depth = max(depth, len(one))
				}
			}
			return depth
		}
		readOnly := deepest(ReadOnlyPath)
		return readOnly >= 0 && readOnly > deepest(WritablePath)
	})
}

func IsReadablePath(absPath string) bool {
	absPath = filepath.Clean(strings.TrimSpace(absPath))
	if !filepath.IsAbs(absPath) {
		return false
	}
	if real, err := go_pkg_filesystem.RealPath(absPath); err == nil {
		absPath = real
	}
	if IsDeniedPath(absPath) || IsSensitivePath(absPath) {
		return false
	}
	return go_pkg_filesystem.IsReadable(absPath) || slices.ContainsFunc(ReadablePath, func(root string) bool {
		return IsWithin(root, absPath)
	})
}

func IsOffLimitsReadArg(arg string) bool {
	if IsSensitivePath(arg) {
		return true
	}
	if _, value, ok := strings.Cut(arg, "="); ok && strings.HasPrefix(arg, "-") {
		arg = value
	}
	if !strings.HasPrefix(arg, "/") {
		return false
	}
	return IsUnreadableOutsideHome(arg)
}

func IsUnreadableOutsideHome(absPath string) bool {
	absPath = filepath.Clean(strings.TrimSpace(absPath))
	if !filepath.IsAbs(absPath) {
		return false
	}
	if _, err := os.Lstat(absPath); err != nil {
		return false
	}
	home, err := RealHome()
	if err != nil {
		return true
	}
	real, err := go_pkg_filesystem.RealPath(absPath)
	if err != nil {
		return true
	}
	return !IsWithin(home, real) && !IsReadablePath(real)
}

func IsSensitivePath(absPath string) bool {
	return go_pkg_filesystem.IsSensitive(absPath, SensitivePath)
}

func ResolveLinked(path string) (string, error) {
	real, err := go_pkg_filesystem.RealPath(path)
	if err != nil {
		return "", msg.Wrap(msg.Internal, "go_pkg_filesystem: RealPath", path, err)
	}
	dir, err := go_pkg_filesystem.RealPath(filepath.Dir(path))
	if err != nil {
		return "", msg.Wrap(msg.Internal, "go_pkg_filesystem: RealPath", path, err)
	}
	scope := real
	if IsWithin(dir, real) {
		scope = strings.TrimPrefix(real, dir+string(filepath.Separator))
	}
	if IsDeniedPath(real) || IsSensitivePath(scope) {
		return "", msg.New(msg.Denied, "path", "%s leads to a blocked or sensitive path", path)
	}
	return real, nil
}

func IsWithin(root, path string) bool {
	root = filepath.Clean(root)
	path = filepath.Clean(path)
	return path == root || strings.HasPrefix(path, root+string(filepath.Separator))
}

func RealHome() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	if real, err := go_pkg_filesystem.RealPath(home); err == nil {
		return real, nil
	}
	return home, nil
}

func WorkDirAllowsAll(workDir string) bool {
	if strings.TrimSpace(workDir) == "" {
		return false
	}
	home, err := RealHome()
	if err != nil {
		return false
	}
	dir, err := go_pkg_filesystem.RealPath(workDir)
	if err != nil {
		return false
	}
	return IsWithin(home, dir) && dir != filepath.Clean(home) && !IsDeniedPath(dir) && !IsReadOnlyPath(dir) && !IsSensitivePath(dir)
}

func CheckDirName(field, name string) error {
	switch {
	case strings.TrimSpace(name) == "":
		return msg.New(msg.Invalid, field, "is required")
	case strings.ContainsAny(name, `/\`):
		return msg.New(msg.Invalid, field, "%q cannot contain a path separator", name)
	case strings.HasPrefix(name, "."):
		return msg.New(msg.Invalid, field, "%q cannot start with a dot", name)
	}
	return nil
}

func ResolveSessionID(raw string) (string, error) {
	sessionID := strings.TrimSpace(raw)
	if err := CheckDirName("session_id", sessionID); err != nil {
		return "", err
	}
	return DiskName(SessionsDir, sessionID), nil
}

func ResolveTaskHash(sessionID, raw string) (string, error) {
	taskHash := strings.TrimSpace(raw)
	if err := CheckDirName("task_hash", taskHash); err != nil {
		return "", err
	}
	name := DiskName(PendingDir(sessionID), filepath.Base(PendingMetaPath(sessionID, taskHash)))
	return strings.TrimSuffix(name, ".json"), nil
}

func DiskName(dir, name string) string {
	target, err := os.Lstat(filepath.Join(dir, name))
	if err != nil {
		return name
	}
	entries, err := os.ReadDir(dir)
	if err != nil || slices.ContainsFunc(entries, func(entry os.DirEntry) bool { return entry.Name() == name }) {
		return name
	}
	for _, entry := range entries {
		if info, err := entry.Info(); err == nil && os.SameFile(info, target) {
			return entry.Name()
		}
	}
	return name
}
