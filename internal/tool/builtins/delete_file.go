package builtins

import (
	"context"
	"fmt"
	"os"

	"github.com/smtdfc/nagare/core/hil"
	"github.com/smtdfc/nagare/core/tool/base"
)

type DeleteFileInput struct {
	Path string `json:"path" jsonschema_description:"File to delete"`
}

type DeleteFileOutput struct {
	Path string `json:"path"`
}

var DeleteFileTool = DefineTool(
	"delete_file",
	"Deletes a file",
	func(ctx context.Context, input *DeleteFileInput) (DeleteFileOutput, error) {
		if _, err := hil.Request(ctx, fmt.Sprintf("Delete file %s?", input.Path)); err != nil {
			return DeleteFileOutput{}, err
		}

		if err := os.Remove(input.Path); err != nil {
			return DeleteFileOutput{}, err
		}

		return DeleteFileOutput{Path: input.Path}, nil
	},
	[]base.ToolCategory{base.FileSystem},
)
