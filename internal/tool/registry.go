package tool

import (
	"sort"
	"strings"

	"github.com/smtdfc/nagare/core/tool/base"
	"github.com/smtdfc/nagare/core/tool/builtins"
)

type Metadata struct {
	tool            base.ITool[any, any]
	routingRequired bool
}

type Registry struct {
	tools map[string]Metadata
}

func (t *Registry) FindByName(toolName string) base.ITool[any, any] {
	if metadata, exist := t.tools[toolName]; exist {
		return metadata.tool
	}

	return nil
}

func NewToolRegistry() *Registry {
	return &Registry{
		tools: map[string]Metadata{},
	}
}

func (t *Registry) Register(tool base.ITool[any, any], routingRequired bool) {
	name := tool.GetName()
	t.tools[name] = Metadata{
		tool:            tool,
		routingRequired: routingRequired,
	}
}

func (t *Registry) GetToolList() []base.ITool[any, any] {
	list := make([]base.ITool[any, any], 0, len(t.tools))
	for _, metadata := range t.tools {
		list = append(list, metadata.tool)
	}
	sortTools(list)
	return list
}

func (t *Registry) GetAvailableTools(promoted []string) []base.ITool[any, any] {
	promotedSet := make(map[string]struct{}, len(promoted))
	for _, name := range promoted {
		promotedSet[name] = struct{}{}
	}

	list := make([]base.ITool[any, any], 0, len(t.tools))
	for name, metadata := range t.tools {
		if metadata.routingRequired {
			if _, promoted := promotedSet[name]; !promoted {
				continue
			}
		}
		list = append(list, metadata.tool)
	}
	sortTools(list)
	return list
}

func (t *Registry) AvailableCategories() []string {
	set := make(map[string]struct{})
	for _, metadata := range t.tools {
		if !metadata.routingRequired {
			continue
		}
		for _, category := range metadata.tool.GetCategories() {
			set[category] = struct{}{}
		}
	}

	list := make([]string, 0, len(set))
	for category := range set {
		list = append(list, category)
	}
	sort.Strings(list)
	return list
}

func (t *Registry) Search(categories []string) []ToolSearchMatch {
	wanted := make(map[string]struct{}, len(categories))
	for _, category := range categories {
		normalized := normalizeCategory(category)
		if normalized == "" {
			continue
		}
		wanted[normalized] = struct{}{}
	}

	matches := make([]ToolSearchMatch, 0)
	for name, metadata := range t.tools {
		if !metadata.routingRequired {
			continue
		}
		if len(wanted) > 0 && !matchesAnyCategory(metadata.tool.GetCategories(), wanted) {
			continue
		}
		matches = append(matches, ToolSearchMatch{
			Name:        name,
			Description: metadata.tool.GetDescription(),
			Categories:  metadata.tool.GetCategories(),
		})
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].Name < matches[j].Name
	})
	return matches
}

func normalizeCategory(category string) string {
	category = strings.TrimSpace(category)
	if category == "" || strings.HasPrefix(category, "tool:") {
		return category
	}
	return "tool:" + category
}

func matchesAnyCategory(categories []base.ToolCategory, wanted map[string]struct{}) bool {
	for _, category := range categories {
		if _, ok := wanted[category]; ok {
			return true
		}
	}
	return false
}

func sortTools(list []base.ITool[any, any]) {
	sort.Slice(list, func(i, j int) bool {
		return list[i].GetName() < list[j].GetName()
	})
}

var toolRegistry = NewToolRegistry()

func init() {
	toolRegistry.Register(builtins.GetOSInfoTool, false)
	toolRegistry.Register(builtins.GetCurrentTimeTool, false)
	toolRegistry.Register(toolSearchTool, false)
	toolRegistry.Register(executeTool, false)

	toolRegistry.Register(builtins.ReadFileTool, true)
	toolRegistry.Register(builtins.ListDirectoryTool, true)
	toolRegistry.Register(builtins.CreateDirectoryTool, true)
	toolRegistry.Register(builtins.SearchFilesTool, true)
	toolRegistry.Register(builtins.GetWorkingDirectoryTool, true)
	toolRegistry.Register(builtins.WriteFileTool, true)
	toolRegistry.Register(builtins.DeleteFileTool, true)
	toolRegistry.Register(builtins.RunCommandTool, true)
	toolRegistry.Register(builtins.HTTPRequestTool, true)
	toolRegistry.Register(builtins.GetEnvTool, true)

	toolRegistry.Register(builtins.GetWeatherTool, true)
	toolRegistry.Register(builtins.VolumeControlTool, true)
	toolRegistry.Register(builtins.PowerControlTool, true)
	toolRegistry.Register(builtins.ProcessManagerTool, true)
	toolRegistry.Register(builtins.BrightnessControlTool, true)
	toolRegistry.Register(builtins.OpenBrowserTool, true)
	toolRegistry.Register(builtins.GetUserDirectoriesTool, true)
	toolRegistry.Register(builtins.DownloadFileTool, true)

	toolRegistry.Register(builtins.AppendFileTool, true)
	toolRegistry.Register(builtins.CopyFileTool, true)
	toolRegistry.Register(builtins.MoveFileTool, true)
	toolRegistry.Register(builtins.FindFilesTool, true)
	toolRegistry.Register(builtins.StatFileTool, true)
	toolRegistry.Register(builtins.TrashTool, true)
	toolRegistry.Register(builtins.ArchiveTool, true)
	toolRegistry.Register(builtins.HashTool, true)
	toolRegistry.Register(builtins.ScreenshotTool, true)
	toolRegistry.Register(builtins.GetActiveDisplayTool, true)
}
