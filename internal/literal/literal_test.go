package literal_test

import (
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/internal/literal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseAndFormat(t *testing.T) {
	t.Parallel()

	var vals []*int
	require.NoError(t, literal.Parse("[1, null, -2]", &vals))
	assert.Equal(t, "[1,null,-2]", literal.Format(vals))
	assert.Equal(t, "[]", literal.Format([]int(nil)))

	require.ErrorContains(t, literal.Parse("[1", &vals), `parsing "[1"`)
	assert.Panics(t, func() { literal.Format([]func(){func() {}}) })
}
