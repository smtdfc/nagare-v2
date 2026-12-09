package builtins

import (
	"context"
	"os"

	"github.com/smtdfc/nagare/core/tool/base"
)

type ReadFileInput struct {
	Path string `json:"path" jsonschema_description:"File to read"`
}

type ReadFileOutput struct {
	Path    string `json:"path"`
	Content string `json:"content"`
	Size    int64  `json:"size"`
}

var ReadFileTool = DefineTool(
	"read_file",
	"Reads the content of a file",
	func(_ context.Context, input *ReadFileInput) (ReadFileOutput, error) {
		data, err := os.ReadFile(input.Path)
		if err != nil {
			return ReadFileOutput{}, err
		}

		info, err := os.Stat(input.Path)
		if err != nil {
			return ReadFileOutput{}, err
		}

		return ReadFileOutput{
			Path:    input.Path,
			Content: string(data),
			Size:    info.Size(),
		}, nil
	},
	[]base.ToolCategory{base.FileSystem},
)
