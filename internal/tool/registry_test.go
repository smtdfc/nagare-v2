package tool

import (
	"context"
	"testing"

	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/core/tool/base"
	"github.com/smtdfc/nagare/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeTool struct {
	name     string
	execOut  string
	execErr  error
	calls    int
	lastArgs string
}

func (f *fakeTool) GetName() string                    { return f.name }
func (f *fakeTool) GetDescription() string             { return "desc" }
func (f *fakeTool) GetArgSchema() string               { return `{}` }
func (f *fakeTool) GetCategories() []base.ToolCategory { return nil }
func (f *fakeTool) Execute(_ context.Context, args string) (string, error) {
	f.calls++
	f.lastArgs = args
	return f.execOut, f.execErr
}

func TestRegistry_RegisterAndGetToolList(t *testing.T) {
	registry := NewToolRegistry()
	registry.Register(&fakeTool{name: "lookup"}, true)
	registry.Register(&fakeTool{name: "render"}, false)

	list := registry.GetToolList()
	require.Len(t, list, 2)

	names := make(map[string]bool)
	for _, t := range list {
		names[t.GetName()] = true
	}
	assert.True(t, names["lookup"])
	assert.True(t, names["render"])
}

func TestRegistry_FindByName(t *testing.T) {
	registry := NewToolRegistry()
	tool := &fakeTool{name: "lookup"}
	registry.Register(tool, true)

	found := registry.FindByName("lookup")
	require.NotNil(t, found)
	assert.Equal(t, "lookup", found.GetName())

	assert.Nil(t, registry.FindByName("missing"))
}

func TestRegistry_RegisterOverwritesSameName(t *testing.T) {
	registry := NewToolRegistry()
	registry.Register(&fakeTool{name: "lookup"}, true)
	registry.Register(&fakeTool{name: "lookup"}, false)

	list := registry.GetToolList()
	require.Len(t, list, 1)
}

func TestRegistry_EmptyListIsNonNil(t *testing.T) {
	registry := NewToolRegistry()

	list := registry.GetToolList()

	assert.NotNil(t, list)
	assert.Empty(t, list)
}

func TestManager_GetRegistry(t *testing.T) {
	manager := NewToolManager()

	registry := manager.GetRegistry()

	require.NotNil(t, registry)
	assert.Same(t, toolRegistry, registry)
}

func TestGlobalRegistry_HasBuiltinsRegistered(t *testing.T) {
	manager := NewToolManager()

	require.NotNil(t, manager.GetRegistry().FindByName("get_current_time"))
	require.NotNil(t, manager.GetRegistry().FindByName("get_os_info"))

	names := map[string]bool{}
	for _, t := range manager.GetRegistry().GetToolList() {
		names[t.GetName()] = true
	}
	assert.True(t, names["get_current_time"])
	assert.True(t, names["get_os_info"])
}

func TestManager_Call_ExecutesRegisteredTool(t *testing.T) {
	manager := NewToolManager()
	tool := &fakeTool{name: "lookup", execOut: `{"answer":"42"}`}
	manager.GetRegistry().Register(tool, false)

	call := message.NewToolCallMessage("call-1", "lookup", `{"q":"x"}`)
	result, err := manager.Call(context.Background(), call)

	require.NoError(t, err)
	assert.Equal(t, `{"answer":"42"}`, result)
	assert.Equal(t, 1, tool.calls)
	assert.Equal(t, `{"q":"x"}`, tool.lastArgs)
}

func TestManager_Call_ReturnsErrToolNotFound(t *testing.T) {
	manager := NewToolManager()

	call := message.NewToolCallMessage("call-1", "missing", "{}")
	_, err := manager.Call(context.Background(), call)

	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrToolNotFound)
}

func TestManager_Call_PropagatesToolError(t *testing.T) {
	manager := NewToolManager()
	tool := &fakeTool{name: "lookup", execErr: assert.AnError}
	manager.GetRegistry().Register(tool, false)

	call := message.NewToolCallMessage("call-1", "lookup", `{}`)
	_, err := manager.Call(context.Background(), call)

	require.Error(t, err)
	assert.ErrorIs(t, err, assert.AnError)
}
