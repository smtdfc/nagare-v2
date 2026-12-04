package tool

import (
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
	return list
}

var toolRegistry = NewToolRegistry()

func init() {
	toolRegistry.Register(builtins.GetOSInfoTool, false)
	toolRegistry.Register(builtins.GetCurrentTimeTool, false)
}
