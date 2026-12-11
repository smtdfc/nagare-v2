package tool

import (
	"context"
	"encoding/json"

	"github.com/smtdfc/nagare/core/tool/base"
	"github.com/smtdfc/nagare/core/tool/builtins"
)

const FindToolsName = "find_tool_by_categories"

type ToolSearchInput struct {
	Categories []string `json:"categories" jsonschema_description:"Tool categories to look up, for example tool:fs-read / tool:fs-write / tool:fs-organize / tool:display / tool:shell / tool:network / tool:environment / tool:process / tool:power / tool:audio / tool:browser / tool:weather"`
}

type ToolSearchMatch struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Categories  []string `json:"categories"`
}

type ToolSearchOutput struct {
	Tools []ToolSearchMatch `json:"tools"`
}

var toolSearchTool = builtins.DefineTool(
	FindToolsName,
	"Finds tools by category. Matching tools become available to the model on the following turns.",
	func(_ context.Context, input *ToolSearchInput) (ToolSearchOutput, error) {
		return ToolSearchOutput{Tools: toolRegistry.Search(input.Categories)}, nil
	},
	[]base.ToolCategory{base.System},
)

func ParseToolSearchResult(result string) []string {
	var output ToolSearchOutput
	if err := json.Unmarshal([]byte(result), &output); err != nil {
		return nil
	}

	names := make([]string, 0, len(output.Tools))
	for _, match := range output.Tools {
		names = append(names, match.Name)
	}
	return names
}
