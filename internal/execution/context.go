package execution

import (
	"context"

	"github.com/smtdfc/nagare/core/hil"
	"github.com/smtdfc/nagare/core/tool"
)

type Context struct {
	context.Context
	ToolMgr   *tool.Manager
	HIL       *hil.Manager
	sessionID string
	invokeID  string
}

func (c *Context) WithToolManager(toolMgr *tool.Manager) *Context {
	c.ToolMgr = toolMgr
	return c
}

func (c *Context) WithHIL(hilMgr *hil.Manager) *Context {
	c.HIL = hilMgr
	return c
}

func (c *Context) WithSession(sessionID, invokeID string) *Context {
	c.sessionID = sessionID
	c.invokeID = invokeID
	return c
}

func (c *Context) GetSessionID() string {
	return c.sessionID
}

func (c *Context) GetInvokeID() string {
	return c.invokeID
}

func NewContext(context context.Context) *Context {
	return &Context{Context: context}
}
