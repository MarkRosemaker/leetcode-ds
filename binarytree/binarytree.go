// Package binarytree is LeetCode's binary tree, TreeNode, built from and
// written in LeetCode's text format: the values in level order, with null
// for a missing child, as in [1,null,2,3].
//
// A solution aliases it, so that its code pastes into LeetCode unchanged:
//
//	type TreeNode = binarytree.Node[int]
package binarytree

import (
	"errors"
	"fmt"

	"github.com/MarkRosemaker/leetcode-ds/internal/literal"
)

// Node is a node of a binary tree, with LeetCode's field names.
type Node[T any] struct {
	Val   T
	Left  *Node[T]
	Right *Node[T]
}

// ErrCycle is the panic of Values, String and Equal on a tree with a node
// below itself, which has no end.
var ErrCycle = errors.New("binarytree: a node is below itself")

// Parse builds a tree from LeetCode's text, such as [1,null,2,3].
func Parse[T any](s string) (*Node[T], error) {
	var vals []*T
	if err := literal.Parse(s, &vals); err != nil {
		return nil, fmt.Errorf("binarytree: %w", err)
	}

	return FromSlice(vals)
}

// MustParse is Parse for text known to be valid, as in tests. It panics on an error.
func MustParse[T any](s string) *Node[T] {
	root, err := Parse[T](s)
	if err != nil {
		panic(err)
	}

	return root
}

// FromSlice builds a tree from its values in level order, nil for null.
// Each node that is not null takes the next two values as its children.
func FromSlice[T any](vals []*T) (*Node[T], error) {
	if len(vals) == 0 || vals[0] == nil {
		if len(vals) > 1 {
			return nil, fmt.Errorf("binarytree: %d values after a null root", len(vals)-1)
		}

		return nil, nil
	}

	root := &Node[T]{Val: *vals[0]}
	parents := []*Node[T]{root}

	for i := 1; i < len(vals); i += 2 {
		if len(parents) == 0 {
			return nil, fmt.Errorf("binarytree: value %d has no parent: only %d values fit", i+1, i)
		}

		p := parents[0]
		parents = parents[1:]

		p.Left = newNode(vals[i])
		if i+1 < len(vals) {
			p.Right = newNode(vals[i+1])
		}

		for _, c := range []*Node[T]{p.Left, p.Right} {
			if c != nil {
				parents = append(parents, c)
			}
		}
	}

	return root, nil
}

func newNode[T any](v *T) *Node[T] {
	if v == nil {
		return nil
	}

	return &Node[T]{Val: *v}
}

// Values returns the values in level order, nil for null, without trailing
// nulls: what FromSlice takes. A subtree in two places, as a solution that
// remembers its results builds for problem 894, is written in both. It panics
// with ErrCycle on a cycle.
func (n *Node[T]) Values() []*T {
	if n.cyclic(map[*Node[T]]bool{}) {
		panic(ErrCycle)
	}

	var (
		vals  []*T
		queue = []*Node[T]{n}
	)

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]

		if cur == nil {
			vals = append(vals, nil)

			continue
		}

		vals = append(vals, &cur.Val)
		queue = append(queue, cur.Left, cur.Right)
	}

	for len(vals) > 0 && vals[len(vals)-1] == nil {
		vals = vals[:len(vals)-1]
	}

	return vals
}

// cyclic reports whether a node of the tree is below itself. The map says of
// each node visited whether it is above n.
func (n *Node[T]) cyclic(above map[*Node[T]]bool) bool {
	if n == nil {
		return false
	}

	if isAbove, visited := above[n]; visited {
		return isAbove
	}

	above[n] = true
	if n.Left.cyclic(above) || n.Right.cyclic(above) {
		return true
	}

	above[n] = false

	return false
}

// String writes the tree in LeetCode's text format, such as [1,null,2,3],
// so that a failing test shows what LeetCode would.
func (n *Node[T]) String() string { return literal.Format(n.Values()) }

// Equal reports whether two trees have the same shape and values.
func (n *Node[T]) Equal(other *Node[T]) bool { return n.String() == other.String() }
