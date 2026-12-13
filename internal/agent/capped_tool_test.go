package agent

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"charm.land/fantasy"
	"github.com/stretchr/testify/require"
)

func TestCapToolResultsBoundsOversizedResult(t *testing.T) {
	t.Parallel()

	const limit = 1000
	full := strings.Repeat("a", 2000) + strings.Repeat("m", 5000) + strings.Repeat("z", 2000)
	inner := &fakeTool{name: "bash", resp: fantasy.NewTextResponse(full)}
	tool := capToolResults([]fantasy.AgentTool{inner}, t.TempDir(), limit)[0]

	resp, err := tool.Run(t.Context(), fantasy.ToolCall{ID: "call-1", Name: "bash"})
	require.NoError(t, err)
	require.Less(t, len(resp.Content), limit+512)
	require.True(t, strings.HasPrefix(resp.Content, strings.Repeat("a", limit/2)), "keeps the head")
	require.True(t, strings.HasSuffix(resp.Content, strings.Repeat("z", limit/2)), "keeps the tail, where results and errors are")
	require.NotContains(t, resp.Content, "mm")

	match := regexp.MustCompile(`Full output: (\S+);`).FindStringSubmatch(resp.Content)
	require.Len(t, match, 2)
	spilled, err := os.ReadFile(match[1])
	require.NoError(t, err)
	require.Equal(t, full, string(spilled))
}

func TestCapToolResultsKeepsSmallResult(t *testing.T) {
	t.Parallel()

	inner := &fakeTool{name: "view", resp: fantasy.NewTextResponse("ok")}
	tool := capToolResults([]fantasy.AgentTool{inner}, t.TempDir(), maxToolResultBytes)[0]

	resp, err := tool.Run(t.Context(), fantasy.ToolCall{ID: "call-1", Name: "view"})
	require.NoError(t, err)
	require.Equal(t, "ok", resp.Content)
	require.Equal(t, "view", tool.Info().Name)
}

// TestToolResultLimit verifies the cap scales with the context window
// within its floor and ceiling.
func TestToolResultLimit(t *testing.T) {
	t.Parallel()
	require.Equal(t, maxToolResultBytes, toolResultLimit(0))
	require.Equal(t, maxToolResultBytes, toolResultLimit(1_000_000))
	require.Equal(t, 13107, toolResultLimit(32768))
	require.Equal(t, minToolResultBytes, toolResultLimit(8192))
}

// TestTailUTF8 verifies the tail never starts inside a rune.
func TestTailUTF8(t *testing.T) {
	t.Parallel()
	require.Equal(t, "é", tailUTF8("aé", 2))
	require.Equal(t, "", tailUTF8("é", 1))
	require.Equal(t, "abc", tailUTF8("abc", 10))
}
