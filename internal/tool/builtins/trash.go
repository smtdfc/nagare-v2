package builtins

import (
	"context"
	"fmt"

	"github.com/smtdfc/nagare/core/hil"
	"github.com/smtdfc/nagare/core/tool/base"
	system "github.com/smtdfc/nagare/pkgs/system"
)

type TrashInput struct {
	Path string `json:"path" jsonschema_description:"File or directory to move into the system trash"`
}

type TrashOutput struct {
	Path   string `json:"path"`
	Target string `json:"target"`
}

var TrashTool = DefineTool(
	"trash",
	"Moves a file or directory into the operating system trash instead of deleting it",
	func(ctx context.Context, input *TrashInput) (TrashOutput, error) {
		if input.Path == "" {
			return TrashOutput{}, fmt.Errorf("path is required")
		}

		if _, err := hil.Request(ctx, fmt.Sprintf("Move %s to the trash?", input.Path)); err != nil {
			return TrashOutput{}, err
		}

		target, err := system.TrashMove(input.Path)
		if err != nil {
			return TrashOutput{}, err
		}

		return TrashOutput{Path: input.Path, Target: target}, nil
	},
	[]base.ToolCategory{base.FileSystem},
)
