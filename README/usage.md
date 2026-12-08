Alias the type in a solution, as LeetCode declares it:

```go
type TreeNode = binarytree.Node[int]

func invertTree(root *TreeNode) *TreeNode {
	if root != nil {
		root.Left, root.Right = invertTree(root.Right), invertTree(root.Left)
	}

	return root
}
```

Build inputs from LeetCode's text, and compare results with it:

```go
root := binarytree.MustParse[int]("[4,2,7,1,3,6,9]") // Parse returns an error instead
got := invertTree(root)

got.String()                                             // [4,7,2,9,6,3,1]
got.Equal(binarytree.MustParse[int]("[4,7,2,9,6,3,1]")) // true
```

`null` is a missing node, never a value, so every `int` survives, including
`math.MaxInt` and `math.MinInt`. `FromSlice` builds a tree from `[]*int`,
nil for null, and `Values` gives that slice back. `linkedlist` works the
same, with `[]int`. Malformed text, such as a value with no parent left to
take it, is an error rather than a panic.
