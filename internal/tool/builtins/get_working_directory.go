package builtins

import (
	"context"
	"os"

	"github.com/smtdfc/nagare/core/tool/base"
)

type GetWorkingDirectoryInput struct{}

type GetWorkingDirectoryOutput struct {
	Path string `json:"path"`
}

var GetWorkingDirectoryTool = DefineTool(
	"get_working_directory",
	"Returns the current working directory",
	func(_ context.Context, _ *GetWorkingDirectoryInput) (GetWorkingDirectoryOutput, error) {
		path, err := os.Getwd()
		if err != nil {
			return GetWorkingDirectoryOutput{}, err
		}
		return GetWorkingDirectoryOutput{Path: path}, nil
	},
	[]base.ToolCategory{base.FileSystem},
)
