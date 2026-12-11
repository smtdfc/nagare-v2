package builtins

import (
	"context"
	"fmt"
	"os"

	"github.com/smtdfc/nagare/core/hil"
	"github.com/smtdfc/nagare/core/tool/base"
)

type MoveFileInput struct {
	Source      string `json:"source" jsonschema_description:"File or directory to move or rename"`
	Destination string `json:"destination" jsonschema_description:"Destination path, or a directory to move into"`
}

type MoveFileOutput struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
}

var MoveFileTool = DefineTool(
	"move_file",
	"Moves or renames a file or directory",
	func(ctx context.Context, input *MoveFileInput) (MoveFileOutput, error) {
		if input.Source == "" || input.Destination == "" {
			return MoveFileOutput{}, fmt.Errorf("source and destination cannot be empty")
		}
		if _, err := os.Stat(input.Source); err != nil {
			return MoveFileOutput{}, fmt.Errorf("source does not exist: %w", err)
		}

		if _, err := hil.Request(ctx, fmt.Sprintf("Move %s to %s?", input.Source, input.Destination)); err != nil {
			return MoveFileOutput{}, err
		}

		if err := os.Rename(input.Source, input.Destination); err != nil {
			return MoveFileOutput{}, err
		}

		return MoveFileOutput{Source: input.Source, Destination: input.Destination}, nil
	},
	[]base.ToolCategory{base.FsOrganize},
)
