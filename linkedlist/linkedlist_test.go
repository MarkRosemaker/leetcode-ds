package linkedlist_test

import (
	"fmt"
	"testing"

	"github.com/MarkRosemaker/leetcode-ds/linkedlist"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type ListNode = linkedlist.Node[int]

func TestRoundTrip(t *testing.T) {
	t.Parallel()

	for _, s := range []string{"[]", "[1]", "[1,2,3]", "[9223372036854775807,-9223372036854775808]"} {
		head, err := linkedlist.Parse[int](s)
		require.NoError(t, err, s)
		assert.Equal(t, s, head.String())
	}
}

func TestParse(t *testing.T) {
	t.Parallel()

	assert.Equal(t, &ListNode{Val: 1, Next: &ListNode{Val: 2}}, linkedlist.MustParse[int]("[1, 2]"))
	assert.Nil(t, linkedlist.MustParse[int]("[]"))
	assert.Equal(t, []string{"a", "b"}, linkedlist.MustParse[string](`["a","b"]`).Values())

	for s, msg := range map[string]string{
		"":         "linkedlist: parsing",
		"[1,":      "linkedlist: parsing",
		`["a"]`:    "linkedlist: parsing",
		"[1,null]": "linkedlist: value 2 is null",
	} {
		_, err := linkedlist.Parse[int](s)
		require.ErrorContains(t, err, msg, s)
	}

	assert.Panics(t, func() { linkedlist.MustParse[int]("[1,") })
}

func TestFromSlice(t *testing.T) {
	t.Parallel()

	assert.Equal(t, []int{1, 2, 3}, linkedlist.FromSlice([]int{1, 2, 3}).Values())
	assert.Nil(t, linkedlist.FromSlice[int](nil))
	assert.Empty(t, (*ListNode)(nil).Values())
}

func TestEqual(t *testing.T) {
	t.Parallel()

	a := linkedlist.MustParse[int]("[1,2]")
	assert.True(t, a.Equal(&ListNode{Val: 1, Next: &ListNode{Val: 2}}))
	assert.False(t, a.Equal(linkedlist.MustParse[int]("[1,2,3]")))
	assert.True(t, (*ListNode)(nil).Equal(nil))
}

func TestCycle(t *testing.T) {
	t.Parallel()

	head := linkedlist.MustParse[int]("[1,2]")
	head.Next.Next = head

	assert.PanicsWithValue(t, linkedlist.ErrCycle, func() { _ = head.String() })
}

func Example() {
	type ListNode = linkedlist.Node[int]

	reverse := func(head *ListNode) *ListNode {
		var prev *ListNode
		for head != nil {
			head.Next, prev, head = prev, head, head.Next
		}

		return prev
	}

	got := reverse(linkedlist.MustParse[int]("[1,2,3]"))
	fmt.Println(got, got.Equal(linkedlist.MustParse[int]("[3,2,1]")))
	// Output: [3,2,1] true
}
