# Architecture

- `binarytree` and `linkedlist` each declare one generic `Node` with
  LeetCode's field names, so that `type TreeNode = binarytree.Node[int]`
  makes a solution's code LeetCode's. Each has `Parse`, `MustParse` and
  `FromSlice` to build, and `Values`, `String` and `Equal` to read back.
  `Equal` compares the text form, so it and a failing test's output agree.
- `internal/literal` reads and writes the text, which is JSON, with
  `encoding/json/v2`: one way for every structure. A tree reads into `[]*T`,
  so that `null` is a missing node and never a value.
- `Values`, `String` and `Equal` panic with `ErrCycle` on a cycle, which a buggy
  solution can build, rather than loop forever. A tree may hold one subtree in two
  places: a solution to problem 894 that remembers its results builds such trees,
  and LeetCode accepts them.
- Only types LeetCode itself hands over belong here. A solution importing
  anything else would not paste into LeetCode's editor.
