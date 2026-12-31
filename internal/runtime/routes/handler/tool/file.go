package tool

import (
	"slices"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	runtimetooladapter "github.com/pardnchiu/agenvoy/internal/runtime/toolAdapter"
)

func toolFiles(dir string) []filesystem.TextFile {
	list := filesystem.ReadTextFiles(dir)
	slices.SortStableFunc(list, func(a, b filesystem.TextFile) int {
		switch {
		case a.Path == b.Path:
			return 0
		case a.Path == "tool.json":
			return -1
		case b.Path == "tool.json":
			return 1
		}
		return 0
	})
	return list
}

func toolNames(translator *runtimetooladapter.Translator) []string {
	var names []string
	for _, tool := range translator.GetTools() {
		if fn, ok := tool["function"].(map[string]any); ok {
			if name, ok := fn["name"].(string); ok {
				names = append(names, name)
			}
		}
	}
	return names
}
