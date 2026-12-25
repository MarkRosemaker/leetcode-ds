package binarytree_test

import (
	"fmt"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/binarytree"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type TreeNode = binarytree.Node[int]

func TestRoundTrip(t *testing.T) {
	t.Parallel()

	for _, s := range []string{
		"[]",
		"[1]",
		"[1,2]",
		"[1,null,2]",
		"[1,2,null,3]",      // left-only chain
		"[1,null,2,null,3]", // right-only chain
		"[1,null,2,3]",      // null in the middle
		"[5,4,8,11,null,13,4,7,2,null,null,null,1]",
		"[9223372036854775807,-9223372036854775808,0]",
	} {
		root, err := binarytree.Parse[int](s)
		require.NoError(t, err, s)
		assert.Equal(t, s, root.String())
	}
}

func TestParse(t *testing.T) {
	t.Parallel()

	assert.Equal(t, &TreeNode{
		Val:   1,
		Right: &TreeNode{Val: 2, Left: &TreeNode{Val: 3}},
	}, binarytree.MustParse[int]("[1, null, 2, 3]"))

	// LeetCode trims trailing nulls; reading them is harmless.
	assert.Equal(t, "[1,2]", binarytree.MustParse[int]("[1,2,null]").String())
	assert.Nil(t, binarytree.MustParse[int]("[null]"))

	words := binarytree.MustParse[string](`["a",null,"b"]`)
	assert.Equal(t, "b", words.Right.Val)
	assert.Equal(t, `["a",null,"b"]`, words.String())
}

func TestParse_malformed(t *testing.T) {
	t.Parallel()

	for s, msg := range map[string]string{
		"":                "binarytree: parsing",
		"[1,":             "binarytree: parsing",
		`["a"]`:           "binarytree: parsing",
		"[1.5]":           "binarytree: parsing",
		"[null,1]":        "binarytree: 1 values after a null root",
		"[1,null,null,2]": "binarytree: value 4 has no parent: only 3 values fit",
	} {
		_, err := binarytree.Parse[int](s)
		require.ErrorContains(t, err, msg, s)
	}

	assert.Panics(t, func() { binarytree.MustParse[int]("[1,") })
}

func TestFromSlice(t *testing.T) {
	t.Parallel()

	one, two := 1, 2
	root, err := binarytree.FromSlice([]*int{&one, nil, &two})
	require.NoError(t, err)
	assert.Equal(t, []*int{&one, nil, &two}, root.Values())

	root, err = binarytree.FromSlice[int](nil)
	require.NoError(t, err)
	assert.Nil(t, root)
	assert.Empty(t, root.Values())
}

func TestEqual(t *testing.T) {
	t.Parallel()

	a := binarytree.MustParse[int]("[1,2,3]")
	assert.True(t, a.Equal(&TreeNode{Val: 1, Left: &TreeNode{Val: 2}, Right: &TreeNode{Val: 3}}))
	assert.False(t, a.Equal(binarytree.MustParse[int]("[1,3,2]")))
	assert.False(t, a.Equal(nil))
	assert.True(t, (*TreeNode)(nil).Equal(nil))
}

func TestCycle(t *testing.T) {
	t.Parallel()

	root := &TreeNode{Val: 1}
	root.Left = root

	assert.PanicsWithValue(t, binarytree.ErrCycle, func() { _ = root.String() })
}

// TestSharedSubtree has one subtree in two places, as a solution to problem 894 that remembers its results does.
func TestSharedSubtree(t *testing.T) {
	t.Parallel()

	leaf := &TreeNode{}
	three := &TreeNode{Left: leaf, Right: leaf}
	seven := &TreeNode{Left: three, Right: three}

	assert.Equal(t, "[0,0,0,0,0,0,0]", seven.String())
	assert.True(t, seven.Equal(binarytree.MustParse[int]("[0,0,0,0,0,0,0]")))
}

func TestString_unformattable(t *testing.T) {
	t.Parallel()

	f := func() {}
	root, err := binarytree.FromSlice([]*func(){&f})
	require.NoError(t, err)
	assert.Panics(t, func() { _ = root.String() })
}

func Example() {
	type TreeNode = binarytree.Node[int]

	root := binarytree.MustParse[int]("[1,null,2,3]")

	var invert func(*TreeNode) *TreeNode

	invert = func(n *TreeNode) *TreeNode {
		if n != nil {
			n.Left, n.Right = invert(n.Right), invert(n.Left)
		}

		return n
	}

	got := invert(root)
	fmt.Println(got, got.Equal(binarytree.MustParse[int]("[1,2,null,null,3]")))
	// Output: [1,2,null,null,3] true
}
