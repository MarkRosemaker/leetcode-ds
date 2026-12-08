// Package linkedlist is LeetCode's singly linked list, ListNode, built from
// and written in LeetCode's text format, as in [1,2,3].
//
// A solution aliases it, so that its code pastes into LeetCode unchanged:
//
//	type ListNode = linkedlist.Node[int]
package linkedlist

import (
	"errors"
	"fmt"
	"slices"

	"github.com/MarkRosemaker/leetcode-ds/internal/literal"
)

// Node is a node of a linked list, with LeetCode's field names.
type Node[T any] struct {
	Val  T
	Next *Node[T]
}

// ErrCycle is the panic of Values, String and Equal on a list that reaches
// a node twice.
var ErrCycle = errors.New("linkedlist: a node is reached twice")

// Parse builds a list from LeetCode's text, such as [1,2,3].
func Parse[T any](s string) (*Node[T], error) {
	var ptrs []*T
	if err := literal.Parse(s, &ptrs); err != nil {
		return nil, fmt.Errorf("linkedlist: %w", err)
	}

	vals := make([]T, len(ptrs))

	for i, p := range ptrs {
		if p == nil {
			return nil, fmt.Errorf("linkedlist: value %d is null", i+1)
		}

		vals[i] = *p
	}

	return FromSlice(vals), nil
}

// MustParse is Parse for text known to be valid, as in tests. It panics on an error.
func MustParse[T any](s string) *Node[T] {
	head, err := Parse[T](s)
	if err != nil {
		panic(err)
	}

	return head
}

// FromSlice builds a list of the values, in order.
func FromSlice[T any](vals []T) *Node[T] {
	var head *Node[T]

	for _, val := range slices.Backward(vals) {
		head = &Node[T]{Val: val, Next: head}
	}

	return head
}

// Values returns the values in order: what FromSlice takes. It panics with
// ErrCycle on a cycle.
func (n *Node[T]) Values() []T {
	vals := []T{}
	seen := map[*Node[T]]bool{}

	for ; n != nil; n = n.Next {
		if seen[n] {
			panic(ErrCycle)
		}

		seen[n] = true
		vals = append(vals, n.Val)
	}

	return vals
}

// String writes the list in LeetCode's text format, such as [1,2,3], so
// that a failing test shows what LeetCode would.
func (n *Node[T]) String() string { return literal.Format(n.Values()) }

// Equal reports whether two lists hold the same values in the same order.
func (n *Node[T]) Equal(other *Node[T]) bool { return n.String() == other.String() }
