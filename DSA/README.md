# DSA Study Plan — Backend Interview Prep
**Profile:** 2 YOE, targeting ₹25-40 LPA backend/Go roles
**Language:** Solve in Go (build fluency) + Java (for companies requiring Java)

---

## The 10 Patterns That Cover 90% of Interview Questions

| Pattern | Week to Master | Key Problems |
|---------|---------------|-------------|
| Two Pointers | Week 1 | 3Sum, Container Water, Trapping Rain Water |
| Sliding Window | Week 1-2 | Longest Substring, Min Window Substring |
| BFS/DFS (Trees) | Week 2 | Level Order, Path Sum, Serialize/Deserialize |
| BFS/DFS (Graphs) | Week 3 | Number of Islands, Clone Graph |
| Dynamic Programming | Week 4-5 | Coin Change, LCS, Knapsack |
| Heap/Priority Queue | Week 5-6 | Top K, Merge K Lists, Median Stream |
| Binary Search | Week 5 | Search Rotated Array, Find in Matrix |
| Monotonic Stack | Week 7 | Next Greater Element, Largest Rectangle |
| Union-Find | Week 7 | Number of Provinces, Redundant Connection |
| Backtracking | Week 8 | Subsets, Permutations, N-Queens |

---

## Complete Problem List by Pattern

### Arrays & Strings (Week 1)
- [ ] #1 Two Sum
- [ ] #121 Best Time to Buy & Sell Stock
- [ ] #11 Container With Most Water
- [ ] #15 3Sum
- [ ] #238 Product of Array Except Self
- [ ] #189 Rotate Array
- [ ] #42 Trapping Rain Water (Hard — important)
- [ ] #84 Largest Rectangle in Histogram (Hard)
- [ ] #3 Longest Substring Without Repeating
- [ ] #76 Minimum Window Substring (Hard)
- [ ] #49 Group Anagrams
- [ ] #242 Valid Anagram
- [ ] #20 Valid Parentheses
- [ ] #14 Longest Common Prefix
- [ ] #424 Longest Repeating Character Replacement

### Binary Trees (Week 2)
- [ ] #104 Max Depth
- [ ] #226 Invert Binary Tree
- [ ] #102 Level Order Traversal (BFS — very common)
- [ ] #98 Validate BST
- [ ] #235 LCA of BST
- [ ] #112 Path Sum
- [ ] #543 Diameter
- [ ] #297 Serialize/Deserialize (Hard)
- [ ] #199 Right Side View
- [ ] #103 Zigzag Level Order

### Graphs (Week 3)
- [ ] #200 Number of Islands (universal — asked everywhere)
- [ ] #133 Clone Graph
- [ ] #207 Course Schedule
- [ ] #210 Course Schedule II (topological sort)
- [ ] #127 Word Ladder (Hard)
- [ ] #417 Pacific Atlantic Water Flow
- [ ] #547 Number of Provinces
- [ ] #684 Redundant Connection (Union-Find)
- [ ] #743 Network Delay Time (Dijkstra)

### Dynamic Programming (Week 4-5)
- [ ] #70 Climbing Stairs
- [ ] #322 Coin Change
- [ ] #1143 Longest Common Subsequence
- [ ] #300 Longest Increasing Subsequence
- [ ] #416 Partition Equal Subset Sum
- [ ] #139 Word Break
- [ ] #91 Decode Ways
- [ ] #62 Unique Paths
- [ ] #72 Edit Distance
- [ ] #312 Burst Balloons (Hard)
- [ ] #10 Regular Expression Matching (Hard)

### Heaps & Priority Queues (Week 5-6)
- [ ] #347 Top K Frequent Elements
- [ ] #215 Kth Largest Element
- [ ] #23 Merge K Sorted Lists (asked at Razorpay/Zepto)
- [ ] #295 Find Median from Data Stream (Hard)
- [ ] #767 Reorganize String
- [ ] #378 Kth Smallest in Sorted Matrix

### Intervals (Week 6)
- [ ] #56 Merge Intervals
- [ ] #57 Insert Interval
- [ ] #435 Non-overlapping Intervals
- [ ] #253 Meeting Rooms II

### Linked Lists (Week 7)
- [ ] #206 Reverse Linked List
- [ ] #21 Merge Two Sorted Lists
- [ ] #141 Linked List Cycle
- [ ] #19 Remove Nth From End
- [ ] #143 Reorder List
- [ ] #23 Merge K Sorted Lists

### Binary Search (Week 5)
- [ ] #33 Search in Rotated Sorted Array
- [ ] #153 Find Minimum in Rotated Sorted Array
- [ ] #74 Search a 2D Matrix
- [ ] #875 Koko Eating Bananas (binary search on answer)
- [ ] #1011 Capacity to Ship Packages Within D Days

### Backtracking (Week 8)
- [ ] #78 Subsets
- [ ] #46 Permutations
- [ ] #39 Combination Sum
- [ ] #40 Combination Sum II
- [ ] #79 Word Search
- [ ] #131 Palindrome Partitioning
- [ ] #51 N-Queens (Hard)

### Design Problems (Week 9+)
- [ ] #146 LRU Cache (HashMap + Doubly Linked List) — asked at EVERY company
- [ ] #460 LFU Cache (Hard)
- [ ] #295 Find Median from Data Stream

---

## Go Solutions Template

```go
// solutions/two_sum.go
package solutions

// TwoSum returns indices of two numbers that add up to target
// Time: O(n) | Space: O(n)
func TwoSum(nums []int, target int) []int {
    seen := make(map[int]int) // value -> index
    for i, n := range nums {
        complement := target - n
        if j, ok := seen[complement]; ok {
            return []int{j, i}
        }
        seen[n] = i
    }
    return nil
}
```

```go
// solutions/two_sum_test.go
package solutions

import (
    "testing"
    "reflect"
)

func TestTwoSum(t *testing.T) {
    tests := []struct {
        nums   []int
        target int
        want   []int
    }{
        {[]int{2, 7, 11, 15}, 9, []int{0, 1}},
        {[]int{3, 2, 4}, 6, []int{1, 2}},
        {[]int{3, 3}, 6, []int{0, 1}},
    }
    for _, tt := range tests {
        got := TwoSum(tt.nums, tt.target)
        if !reflect.DeepEqual(got, tt.want) {
            t.Errorf("TwoSum(%v, %d) = %v, want %v", tt.nums, tt.target, got, tt.want)
        }
    }
}
```

---

## Interview Time Targets

| Difficulty | Target Time | If You Exceed |
|-----------|-------------|--------------|
| Easy | < 8 min | Practice more |
| Medium | < 18 min | Common — solve, then optimize |
| Hard | < 30 min | Aim for conceptual — full solution is a bonus |

## How to Practice Each Problem
1. Read problem (2 min) — identify pattern
2. Think out loud — narrate approach
3. Code WITHOUT running
4. Test with examples by hand
5. Run and debug
6. Analyze time/space complexity
7. Know 2 alternative approaches

## LeetCode Lists to Follow
- Blind 75: https://neetcode.io/practice (the gold standard)
- Neetcode 150: extends Blind 75
- Company-specific lists: LeetCode Premium → Company filter
