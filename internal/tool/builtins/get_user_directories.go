package builtins

import (
	"context"

	"github.com/smtdfc/nagare/core/tool/base"
	system "github.com/smtdfc/nagare/pkgs/system"
)

type GetUserDirectoriesInput struct{}

type GetUserDirectoriesOutput struct {
	Directories system.UserDirectories `json:"directories"`
}

var GetUserDirectoriesTool = DefineTool(
	"get_user_directories",
	"Returns common user directories such as home, downloads, desktop, documents, temp, config, and cache",
	func(_ context.Context, _ *GetUserDirectoriesInput) (GetUserDirectoriesOutput, error) {
		directories, err := system.GetUserDirectories()
		if err != nil {
			return GetUserDirectoriesOutput{}, err
		}

		return GetUserDirectoriesOutput{Directories: directories}, nil
	},
	[]base.ToolCategory{base.FileSystem},
)
