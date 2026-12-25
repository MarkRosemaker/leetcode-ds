---
tagline: LeetCode's trees and lists, for solving its problems in your own editor.
---

For whoever solves LeetCode's problems in Go with an editor and tests of their own:
the data structures LeetCode hands to a solution, in LeetCode's own shapes,
`binarytree` (TreeNode) and `linkedlist` (ListNode). Each builds from
LeetCode's text format, such as `[1,null,2,3]`, and writes it back, so that
tests read and compare values as LeetCode shows them. Their fields have
LeetCode's names, so a solution that aliases the type pastes into LeetCode's
editor unchanged.
