# Roadmap

- Add the other node types LeetCode hands over when a problem in
  `leetcode-catalog` needs one: the N-ary tree (`Node{Val, Children}`, level
  order with `null` between each node's children), the graph
  (`Node{Val, Neighbors}`, an adjacency list), the list with a random pointer
  (`Node{Val, Next, Random}`, `[[val, randomIndex], ...]`) and the tree with
  next pointers (`Node{Val, Left, Right, Next}`). LeetCode calls all of them
  `Node`, so each needs a package of its own.
- Build a list with a cycle or an intersection from the extra input that
  carries it (141's `pos`, 160's `skipA`). `leetcode-catalog` marks such inputs as
  `Setup` now, apart from a solution's arguments. For 160 it marks all five, so
  that `listA` stands for the parameter `headA` still has to be told.
