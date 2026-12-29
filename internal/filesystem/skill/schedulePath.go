package skill

import (
	"strings"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"
	go_pkg_filesystem_reader "github.com/pardnchiu/go-pkg/filesystem/reader"
	"github.com/pardnchiu/go-pkg/utils/msg"

	agentsexecallowskill "github.com/pardnchiu/agenvoy/internal/agents/exec/allow/skill"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
)

func ResolveSchedulePath(raw string) (string, error) {
	home, err := filesystem.RealHome()
	if err != nil {
		return "", msg.Wrap(msg.Internal, "os: UserHomeDir", "", err)
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return home, nil
	}
	if !strings.HasPrefix(raw, "/") && raw != "~" && !strings.HasPrefix(raw, "~/") {
		return "", msg.New(msg.Invalid, "path", "%q must be absolute: start with / or ~/", raw)
	}
	dir, err := go_pkg_filesystem.AbsPath(home, raw, go_pkg_filesystem.AbsPathOption{})
	if err != nil {
		return "", msg.New(msg.Invalid, "path", "%q cannot be resolved: %w", raw, err)
	}
	if !filesystem.IsWithin(home, dir) || filesystem.IsDeniedPath(dir) || filesystem.IsSensitivePath(dir) {
		return "", msg.New(msg.Denied, "path", "%q is not a folder a schedule may run in; pass one under $HOME", raw)
	}
	if !go_pkg_filesystem_reader.Exists(dir) {
		return "", msg.New(msg.NotFound, "path", "%q", raw)
	}
	if !go_pkg_filesystem_reader.IsDir(dir) {
		return "", msg.New(msg.Invalid, "path", "%q: not a directory", raw)
	}
	return dir, nil
}

func ReadSchedulePath(name string) (string, error) {
	if err := filesystem.CheckDirName("schedule skill name", name); err != nil {
		return "", err
	}
	path := filesystem.ScheduleWorkDirPath(name)
	if !go_pkg_filesystem_reader.Exists(path) {
		return "", nil
	}
	raw, err := go_pkg_filesystem.ReadText(path)
	if err != nil {
		return "", msg.Wrap(msg.Internal, "go_pkg_filesystem: ReadText", path, err)
	}
	return strings.TrimSpace(raw), nil
}

func WriteSchedulePath(name, dir string) (bool, error) {
	before, err := ReadSchedulePath(name)
	if err != nil {
		return false, err
	}
	if before == dir {
		return false, nil
	}
	revoked, err := agentsexecallowskill.Revoke(agentsexecallowskill.ScheduleName(filesystem.DiskName(filesystem.ScheduleSkillsDir, name)))
	if err != nil {
		return false, err
	}
	path := filesystem.ScheduleWorkDirPath(name)
	if err := go_pkg_filesystem.WriteFile(path, dir+"\n", 0644); err != nil {
		return revoked, msg.Wrap(msg.Internal, "go_pkg_filesystem: WriteFile", path, err)
	}
	return revoked, nil
}
