package builtins

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	system "github.com/smtdfc/nagare/pkgs/system"
	"github.com/smtdfc/nagare/core/tool/base"
)

type FindFilesInput struct {
	Directory string `json:"directory" jsonschema_description:"Root directory to search, current directory when empty"`
	Pattern   string `json:"pattern" jsonschema_description:"File name glob, for example *.go or config.*"`
	MaxDepth  int    `json:"max_depth" jsonschema_description:"Maximum recursion depth, 0 for unlimited"`
}

type FindFilesOutput struct {
	Directory string   `json:"directory"`
	Pattern   string   `json:"pattern"`
	Matches   []string `json:"matches"`
	Total     int      `json:"total"`
}

var FindFilesTool = DefineTool(
	"find_files",
	"Recursively finds files whose name matches a glob pattern",
	func(_ context.Context, input *FindFilesInput) (FindFilesOutput, error) {
		if input.Pattern == "" {
			return FindFilesOutput{}, fmt.Errorf("pattern cannot be empty")
		}

		dir := input.Directory
		if dir == "" {
			var err error
			dir, err = os.Getwd()
			if err != nil {
				return FindFilesOutput{}, err
			}
		}
		if resolved, err := system.ResolveFilePath(dir); err == nil {
			dir = resolved
		}

		info, err := os.Stat(dir)
		if err != nil {
			return FindFilesOutput{}, fmt.Errorf("directory does not exist: %w", err)
		}
		if !info.IsDir() {
			return FindFilesOutput{}, fmt.Errorf("path is not a directory")
		}

		// Matches stay unbounded like the v1 tool; the agent picks max_depth
		// to keep results manageable.
		matches := make([]string, 0)
		rootDepth := len(filepath.SplitList(filepath.ToSlash(dir)))
		err = filepath.WalkDir(dir, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if entry.IsDir() {
				if input.MaxDepth > 0 {
					current := len(filepath.SplitList(filepath.ToSlash(path))) - rootDepth
					if current >= input.MaxDepth {
						return filepath.SkipDir
					}
				}
				return nil
			}
			matched, matchErr := filepath.Match(input.Pattern, entry.Name())
			if matchErr != nil {
				return matchErr
			}
			if matched {
				matches = append(matches, path)
			}
			return nil
		})
		if err != nil {
			return FindFilesOutput{}, err
		}

		return FindFilesOutput{
			Directory: dir,
			Pattern:   input.Pattern,
			Matches:   matches,
			Total:     len(matches),
		}, nil
	},
	[]base.ToolCategory{base.FileSystem},
)
