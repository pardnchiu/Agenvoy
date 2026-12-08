// * last modified: 26/11/22
package file

import (
	"context"
	"encoding/json"
	"os"
	"sync"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/internal/filesystem"
	"github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
	toolregister "github.com/pardnchiu/agenvoy/internal/tools/register"
	tooltypes "github.com/pardnchiu/agenvoy/internal/tools/types"
	"github.com/pardnchiu/agenvoy/internal/utils"
)

const (
	defaultReadLimit    = 1 << 11 // 2048
	defaultContextLines = 64
)

func registReadFiles() {
	toolregister.Regist(toolregister.Def{
		Name:        "read_files",
		AlwaysAllow: true,
		Concurrent:  true,
		Description: `Reads text (lines prefixed with non-file row numbers), PDF, DOCX, PPTX, CSV/TSV, images, and audio/video (verbatim transcript).
Use for "read this file", "show me this file", "what does this PDF say", "what is said in this recording", "why did the background / scheduled / chatbot run fail" (~/.config/agenvoy/daemon.log), read_file / cat / head / tail; required before write_file on an existing file. Read back files from this session or an earlier run of the same recurring task only to diff, continue, or cite—never as reference input.
Locate → find_files; open in app → open_file; past versions → restore_file.`,
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"files": map[string]any{
					"type":        "array",
					"description": "Batch all files in one call. Repeating a path joins its results in order.",
					"items": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"path": map[string]any{
								"type":        "string",
								"description": "Absolute or work-dir-relative path: '/abs/path/foo.go', '~/notes.md', 'relative/file.md'.",
							},
							// NOTE: offset/limit 用於未知行號的情況
							"offset": map[string]any{
								"type":        "integer",
								"description": "Pairs with limit (rows unknown): 1-based start (line for text, page for PDF, slide for PPTX, row for CSV); for append-only logs like daemon.log, start near the end.",
								"default":     1,
							},
							"limit": map[string]any{
								"type":        "integer",
								"description": "Pairs with offset: count of lines/pages/slides/rows to read.",
								"default":     defaultReadLimit,
							},
							// NOTE: lines/context_lines 用於已知行號的情況
							"lines": map[string]any{
								"type":        "array",
								"items":       map[string]any{"type": "integer"},
								"description": "Pairs with context_lines (rows known, plain-text only): 1-based row numbers to read around, e.g. [42, 180] from find_files' lines, instead of a wide offset/limit range. Overrides offset and limit.",
							},
							"context_lines": map[string]any{
								"type":        "integer",
								"description": "Pairs with lines: lines before and after each row; 0 shows the rows alone.",
								"default":     defaultContextLines,
							},
							"full": map[string]any{
								"type":        "boolean",
								"description": "true returns every row, bypassing the relevance filter: use before write_file (mode=write would drop omitted parts) or when a filtered read omitted needed rows.",
								"default":     false,
							},
						},
						"required": []string{"path"},
					},
				},
			},
			"required": []string{"files"},
		},
		Handler: func(ctx context.Context, e *tooltypes.Executor, args json.RawMessage) (string, error) {
			var params struct {
				Files []struct {
					Path         string `json:"path"`
					Offset       int    `json:"offset"`
					Limit        int    `json:"limit"`
					Lines        []int  `json:"lines"`
					ContextLines *int   `json:"context_lines"`
					Full         bool   `json:"full"`
				} `json:"files"`
			}
			if err := json.Unmarshal(args, &params); err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Unmarshal", "", err)
			}
			if len(params.Files) == 0 {
				return "", msg.New(msg.Invalid, "files", "required")
			}

			baseDir := boundary.BaseDir(e.WorkDir)
			contents := make([]string, len(params.Files))
			var wg sync.WaitGroup
			for i, file := range params.Files {
				contextLines := defaultContextLines
				if file.ContextLines != nil {
					contextLines = *file.ContextLines
				}

				content, err := readFile(ctx, e, baseDir, file.Path, file.Offset, file.Limit, file.Lines, contextLines)
				if err != nil {
					contents[i] = "error: " + err.Error()
					continue
				}

				contents[i] = content
				if file.Full {
					continue
				}
				wg.Go(func() {
					contents[i] = checkFileRelevance(ctx, e.SessionID, e.Objective, file.Path, content)
				})
			}
			wg.Wait()

			dic := make(map[string]string, len(params.Files))
			for i, f := range params.Files {
				content := contents[i]
				if prev, ok := dic[f.Path]; ok {
					content = prev + "\n" + content
				}
				dic[f.Path] = content
			}

			raw, err := utils.MarshalPlain(dic)
			if err != nil {
				return "", msg.Wrap(msg.Internal, "utils: MarshalPlain", "", err)
			}
			return string(raw), nil
		},
	})
}

func readFile(ctx context.Context, e *tooltypes.Executor, baseDir, path string, offset, limit int, lines []int, contextLines int) (string, error) {
	absPath, err := boundary.ResolveRead(e.SessionID, baseDir, path)
	if err != nil {
		return "", msg.Trace("tools/file/boundary: ResolveRead", "", err)
	}
	if absPath == "" {
		return "", msg.New(msg.Invalid, "path", "required")
	}

	offset = max(offset, 1)
	limit = max(limit, 0)
	if limit == 0 {
		limit = defaultReadLimit
	}

	info, statErr := os.Stat(absPath)
	var content string
	if len(lines) > 0 {
		content, err = filesystem.ReadLines(absPath, lines, contextLines)
	} else {
		content, err = filesystem.ReadFile(ctx, absPath, offset, limit)
	}
	if err != nil {
		return "", err
	}
	if statErr == nil {
		e.MarkRead(absPath, info.ModTime())
	}
	return content, nil
}
