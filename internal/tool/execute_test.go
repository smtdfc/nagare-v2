package tool

import (
	"context"
	"encoding/json"
	"testing"

	apperrors "github.com/smtdfc/nagare/core/errors"
	"github.com/smtdfc/nagare/pkgs/message"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExecuteTool_ExecutesKnownTool(t *testing.T) {
	// get_current_time is a built-in registered at startup (no routing).
	input := map[string]any{
		"name":      "get_current_time",
		"arguments": `{}`,
	}
	out, err := ExecuteToolViaRegistry(context.Background(), input)
	require.NoError(t, err)

	var parsed ExecuteToolOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.NotEmpty(t, parsed.Result)
}

func TestExecuteTool_RejectsEmptyName(t *testing.T) {
	input := map[string]any{"name": "", "arguments": `{}`}
	_, err := ExecuteToolViaRegistry(context.Background(), input)
	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrToolNotFound)
}

func TestExecuteTool_RejectsUnknownTool(t *testing.T) {
	input := map[string]any{"name": "no_such_tool", "arguments": `{}`}
	_, err := ExecuteToolViaRegistry(context.Background(), input)
	require.Error(t, err)
	assert.ErrorIs(t, err, apperrors.ErrToolNotFound)
}

func TestExecuteTool_RejectsRecursion(t *testing.T) {
	input := map[string]any{"name": ExecuteToolName, "arguments": `{}`}
	_, err := ExecuteToolViaRegistry(context.Background(), input)
	require.Error(t, err)
	assert.NotEqual(t, apperrors.ErrToolNotFound, err)
}

// ExecuteToolViaRegistry runs the registry-backed execute_tool callback with
// the given JSON input, mirroring how the agent invokes it.
func ExecuteToolViaRegistry(ctx context.Context, raw map[string]any) (string, error) {
	tool := toolRegistry.FindByName(ExecuteToolName)
	data, _ := json.Marshal(raw)
	return tool.Execute(ctx, string(data))
}

func TestFindToolsByCategories_ReturnsRoutingTools(t *testing.T) {
	tool := toolRegistry.FindByName(FindToolsName)
	require.NotNil(t, tool)

	// filesystem is a routing category (read_file etc. are routingRequired).
	data, _ := json.Marshal(map[string]any{"categories": []string{"tool:filesystem"}})
	out, err := tool.Execute(context.Background(), string(data))
	require.NoError(t, err)

	var result ToolSearchOutput
	require.NoError(t, json.Unmarshal([]byte(out), &result))
	require.NotEmpty(t, result.Tools)
	names := map[string]bool{}
	for _, m := range result.Tools {
		names[m.Name] = true
	}
	assert.True(t, names["read_file"], "read_file must be discoverable under tool:filesystem")
}

func TestFindToolsByCategories_NoMatch(t *testing.T) {
	tool := toolRegistry.FindByName(FindToolsName)
	data, _ := json.Marshal(map[string]any{"categories": []string{"tool:does-not-exist"}})
	out, err := tool.Execute(context.Background(), string(data))
	require.NoError(t, err)

	var result ToolSearchOutput
	require.NoError(t, json.Unmarshal([]byte(out), &result))
	assert.Empty(t, result.Tools)
}

func TestParseToolSearchResult(t *testing.T) {
	payload := `{"tools":[{"name":"read_file","description":"d","categories":["tool:filesystem"]}]}`
	names := ParseToolSearchResult(payload)
	require.Len(t, names, 1)
	assert.Equal(t, "read_file", names[0])
}

func TestParseToolSearchResult_InvalidJSON(t *testing.T) {
	assert.Nil(t, ParseToolSearchResult("not-json"))
}

func TestParseToolSearchResult_EmptyTools(t *testing.T) {
	names := ParseToolSearchResult(`{"tools":[]}`)
	require.NotNil(t, names)
	assert.Empty(t, names)
}

// Ensure the HIL request message type is wired (used by execute/search flows
// that gate sensitive calls behind approval).
func TestHumanApprovalRequestMessage_Wired(t *testing.T) {
	m := message.NewHumanApprovalRequestMessage("req-1", "prompt")
	assert.Equal(t, "req-1", m.RequestID)
	assert.Equal(t, "prompt", m.Prompt)
}
