package execution

import (
	"context"

	"github.com/smtdfc/nagare/core/tool"
)

type Context struct {
	context.Context
	ToolMgr *tool.Manager
}

func (c *Context) WithToolManager(toolMgr *tool.Manager) *Context {
	c.ToolMgr = toolMgr
	return c
}

func NewContext(context context.Context) *Context {
	return &Context{Context: context}
}
