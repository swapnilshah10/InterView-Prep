# Trees & BST — Problem List

## Core Patterns
1. DFS (preorder, inorder, postorder) — recursive + iterative
2. BFS (level order) — queue
3. BST properties (left < root < right)
4. Path problems (root-to-leaf, any path)
5. LCA (Lowest Common Ancestor)

---

## Must-Solve Problems

### DFS Traversals
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 1 | Binary Tree Inorder Traversal | 94 | Easy | left → root → right |
| 2 | Binary Tree Level Order Traversal | 102 | Medium | BFS with queue |
| 3 | Binary Tree Zigzag Level Order | 103 | Medium | alternate direction per level |
| 4 | Maximum Depth of Binary Tree | 104 | Easy | 1 + max(left, right) |
| 5 | Symmetric Tree | 101 | Easy | compare mirror nodes |

### Path Problems
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 6 | Path Sum | 112 | Easy | reduce target by node val |
| 7 | Path Sum II (all paths) | 113 | Medium | backtracking |
| 8 | Binary Tree Maximum Path Sum | 124 | Hard | left_gain + node + right_gain, global max |
| 9 | Sum Root to Leaf Numbers | 129 | Medium | carry sum * 10 down |
| 10 | Diameter of Binary Tree | 543 | Easy | left_depth + right_depth per node |

### BST
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 11 | Validate Binary Search Tree | 98 | Medium | pass min/max bounds |
| 12 | Kth Smallest Element in BST | 230 | Medium | inorder = sorted, count k |
| 13 | Convert Sorted Array to BST | 108 | Easy | mid is root, recurse |
| 14 | Delete Node in BST | 450 | Medium | find successor/predecessor |
| 15 | Lowest Common Ancestor of BST | 235 | Easy | both < root? go left. both > root? go right. |

### General Tree
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 16 | Lowest Common Ancestor of Binary Tree | 236 | Medium | return node if found in subtree |
| 17 | Serialize and Deserialize Binary Tree | 297 | Hard | preorder with null markers |
| 18 | Construct Tree from Preorder + Inorder | 105 | Medium | preorder[0] = root, find in inorder |
| 19 | Flatten Binary Tree to Linked List | 114 | Medium | right = flatten(left), connect |
| 20 | Count Complete Tree Nodes | 222 | Medium | use complete tree property |

### Tries
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 21 | Implement Trie | 208 | Medium | 26-char children, is_end flag |
| 22 | Word Search II | 212 | Hard | DFS + trie for efficient multi-word search |
| 23 | Design Add and Search Words | 211 | Medium | '.' = match any char (DFS) |

---

## Go Solution Template

```go
package trees

type TreeNode struct {
    Val   int
    Left  *TreeNode
    Right *TreeNode
}

// Problem: Maximum Path Sum (Hard — most common hard tree problem)
// Path can start and end at any node. Can go through root.
// Time: O(N), Space: O(H) — height of tree
func maxPathSum(root *TreeNode) int {
    maxSum := -1 << 31 // math.MinInt32
    
    var gain func(node *TreeNode) int
    gain = func(node *TreeNode) int {
        if node == nil {
            return 0
        }
        // Only take positive gains (don't include if negative)
        leftGain := max(0, gain(node.Left))
        rightGain := max(0, gain(node.Right))
        
        // Price through this node (both children + current node)
        priceThrough := node.Val + leftGain + rightGain
        if priceThrough > maxSum {
            maxSum = priceThrough
        }
        
        // Return max single path (can only go one direction to parent)
        return node.Val + max(leftGain, rightGain)
    }
    
    gain(root)
    return maxSum
}

func max(a, b int) int {
    if a > b { return a }
    return b
}

// Problem: LCA of Binary Tree
// Time: O(N), Space: O(H)
func lowestCommonAncestor(root, p, q *TreeNode) *TreeNode {
    if root == nil || root == p || root == q {
        return root
    }
    left := lowestCommonAncestor(root.Left, p, q)
    right := lowestCommonAncestor(root.Right, p, q)
    
    if left != nil && right != nil {
        return root // p in left subtree, q in right subtree
    }
    if left != nil {
        return left
    }
    return right
}

// Problem: Validate BST
// Time: O(N), Space: O(H)
func isValidBST(root *TreeNode) bool {
    return validate(root, -1<<63, 1<<63-1) // math.MinInt64, math.MaxInt64
}

func validate(node *TreeNode, min, max int) bool {
    if node == nil {
        return true
    }
    if node.Val <= min || node.Val >= max {
        return false
    }
    return validate(node.Left, min, node.Val) && validate(node.Right, node.Val, max)
}

// Problem: Level Order Traversal (BFS pattern — memorize this)
func levelOrder(root *TreeNode) [][]int {
    result := [][]int{}
    if root == nil {
        return result
    }
    queue := []*TreeNode{root}
    
    for len(queue) > 0 {
        levelSize := len(queue)
        level := make([]int, 0, levelSize)
        
        for i := 0; i < levelSize; i++ {
            node := queue[0]
            queue = queue[1:]
            level = append(level, node.Val)
            if node.Left != nil { queue = append(queue, node.Left) }
            if node.Right != nil { queue = append(queue, node.Right) }
        }
        result = append(result, level)
    }
    return result
}
```

## Key Relationships
- Inorder of BST = sorted array
- Preorder first element = root
- DFS depth = recursion stack space
- Complete binary tree nodes = use height shortcut (count without visiting all)
