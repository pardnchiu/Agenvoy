package filesystem

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	go_pkg_filesystem "github.com/pardnchiu/go-pkg/filesystem"

	"github.com/pardnchiu/agenvoy/configs"
)

type TextFile struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

func IsBlockedEntry(root, rel string, entry fs.DirEntry) bool {
	return entry.Type()&fs.ModeSymlink != 0 || IsDeniedPath(filepath.Join(root, rel)) || IsSensitivePath(rel)
}

func ReadTextFiles(root string) []TextFile {
	list := make([]TextFile, 0)
	_ = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == root {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return nil
		}
		if strings.HasPrefix(entry.Name(), ".") || IsBlockedEntry(root, rel, entry) {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			return nil
		}

		info, err := entry.Info()
		if err != nil || info.Size() > configs.MAX_DOCUMENT_BYTES {
			return nil
		}
		content, err := go_pkg_filesystem.ReadText(path)
		if err != nil || !utf8.ValidString(content) {
			return nil
		}
		list = append(list, TextFile{Path: filepath.ToSlash(rel), Content: content})
		return nil
	})
	slices.SortFunc(list, func(a, b TextFile) int { return strings.Compare(a.Path, b.Path) })
	return list
}
