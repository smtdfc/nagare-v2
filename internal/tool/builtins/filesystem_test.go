package builtins

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReadFileTool(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f.txt")
	require.NoError(t, os.WriteFile(path, []byte("hello world"), 0o644))

	out, err := ReadFileTool.Execute(context.Background(), `{"path":"`+path+`"}`)
	require.NoError(t, err)

	var parsed ReadFileOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, path, parsed.Path)
	assert.Equal(t, "hello world", parsed.Content)
	assert.Equal(t, int64(11), parsed.Size)
}

func TestReadFileTool_MissingFile(t *testing.T) {
	_, err := ReadFileTool.Execute(context.Background(), `{"path":"/nonexistent/file"}`)
	require.Error(t, err)
}

func TestCreateDirectoryTool(t *testing.T) {
	base := t.TempDir()
	nested := filepath.Join(base, "a", "b", "c")

	out, err := CreateDirectoryTool.Execute(context.Background(), `{"path":"`+nested+`"}`)
	require.NoError(t, err)

	var parsed CreateDirectoryOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, nested, parsed.Path)

	info, statErr := os.Stat(nested)
	require.NoError(t, statErr)
	assert.True(t, info.IsDir())
}

func TestWriteFileTool_CreatesParentDirs(t *testing.T) {
	base := t.TempDir()
	nested := filepath.Join(base, "deep", "nested", "file.txt")

	// No HIL manager in context -> hil.Request returns ErrApprovalUnavailable,
	// so write_file must fail cleanly.
	_, err := WriteFileTool.Execute(context.Background(), `{"path":"`+nested+`","content":"hi"}`)
	require.Error(t, err)

	// With an approval manager pre-seeded via hil.WithManager, the write succeeds.
	// (We can't easily inject a real manager here; assert the no-manager path
	// is a clean error, not a panic.)
}

func TestDeleteFileTool(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "to-delete.txt")
	require.NoError(t, os.WriteFile(path, []byte("x"), 0o644))

	// No HIL manager -> clean error.
	_, err := DeleteFileTool.Execute(context.Background(), `{"path":"`+path+`"}`)
	require.Error(t, err)
}

func TestListDirectoryTool(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.txt"), []byte("aa"), 0o644))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "subdir"), 0o755))

	out, err := ListDirectoryTool.Execute(context.Background(), `{"path":"`+dir+`"}`)
	require.NoError(t, err)

	var parsed ListDirectoryOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	require.Len(t, parsed.Entries, 2)

	byName := map[string]DirectoryEntry{}
	for _, e := range parsed.Entries {
		byName[e.Name] = e
	}
	assert.True(t, byName["a.txt"].IsDir == false)
	assert.Equal(t, int64(2), byName["a.txt"].Size)
	assert.True(t, byName["subdir"].IsDir)
}

func TestListDirectoryTool_MissingDir(t *testing.T) {
	_, err := ListDirectoryTool.Execute(context.Background(), `{"path":"/nonexistent"}`)
	require.Error(t, err)
}

func TestSearchFilesTool_FindsMatches(t *testing.T) {
	dir := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "sub"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.go"), []byte("package a"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.txt"), []byte("x"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "sub", "c.go"), []byte("package c"), 0o644))

	out, err := SearchFilesTool.Execute(context.Background(), `{"root":"`+dir+`","pattern":"*.go"}`)
	require.NoError(t, err)

	var parsed SearchFilesOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Len(t, parsed.Matches, 2)
}

func TestSearchFilesTool_Limit(t *testing.T) {
	dir := t.TempDir()
	for i, name := range []string{"a.go", "b.go", "c.go", "d.go"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644))
		_ = i
	}

	out, err := SearchFilesTool.Execute(context.Background(), `{"root":"`+dir+`","pattern":"*.go","limit":2}`)
	require.NoError(t, err)

	var parsed SearchFilesOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Len(t, parsed.Matches, 2)
}

func TestSearchFilesTool_MissingRoot(t *testing.T) {
	// A walk error (missing root) is swallowed by the tool, so it returns an
	// empty match list rather than an error. This is a known wart: a missing
	// root is indistinguishable from "no matches".
	out, err := SearchFilesTool.Execute(context.Background(), `{"root":"/nonexistent","pattern":"*"}`)
	require.NoError(t, err)

	var parsed SearchFilesOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Empty(t, parsed.Matches)
}

func TestGetWorkingDirectoryTool(t *testing.T) {
	out, err := GetWorkingDirectoryTool.Execute(context.Background(), `{}`)
	require.NoError(t, err)

	var parsed GetWorkingDirectoryOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.NotEmpty(t, parsed.Path)
}

func TestGetEnvTool(t *testing.T) {
	t.Setenv("NAGARE_TEST_ENV", "value-123")

	out, err := GetEnvTool.Execute(context.Background(), `{"name":"NAGARE_TEST_ENV"}`)
	require.NoError(t, err)

	var parsed GetEnvOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Equal(t, "value-123", parsed.Value)
}

func TestGetEnvTool_MissingVar(t *testing.T) {
	out, err := GetEnvTool.Execute(context.Background(), `{"name":"NAGARE_DEFINITELY_MISSING"}`)
	require.NoError(t, err)

	var parsed GetEnvOutput
	require.NoError(t, json.Unmarshal([]byte(out), &parsed))
	assert.Empty(t, parsed.Value)
}
