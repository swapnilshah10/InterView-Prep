// Go Solution Template
// Use this structure for every LeetCode solution you write in this prep.

package solutions

import (
	"container/heap"
	"fmt"
	"math"
	"sort"
	"strings"
)

// Suppress unused import warnings during practice
var _ = fmt.Println
var _ = math.MaxInt64
var _ = sort.Ints
var _ = strings.Builder{}
var _ = heap.Init

// ============================================================
// PROBLEM TEMPLATE
// ============================================================
// Problem: [Title]
// LeetCode: [number]
// Difficulty: Easy / Medium / Hard
// Pattern: Two Pointer / Sliding Window / BFS / DFS / DP / ...
//
// Approach:
//   [1-2 sentences explaining the approach]
//
// Time:  O(?)
// Space: O(?)
// ============================================================

// func solveProblem(input []int) int {
//     // Your solution here
// }

// ============================================================
// COMMON DATA STRUCTURES (copy-paste as needed)
// ============================================================

// TreeNode
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// ListNode
type ListNode struct {
	Val  int
	Next *ListNode
}

// Min Heap
type MinHeap []int

func (h MinHeap) Len() int           { return len(h) }
func (h MinHeap) Less(i, j int) bool { return h[i] < h[j] }
func (h MinHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *MinHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}
func (h *MinHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// Max Heap (negate values)
type MaxHeap []int

func (h MaxHeap) Len() int           { return len(h) }
func (h MaxHeap) Less(i, j int) bool { return h[i] > h[j] } // reversed
func (h MaxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *MaxHeap) Push(x interface{}) {
	*h = append(*h, x.(int))
}
func (h *MaxHeap) Pop() interface{} {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[:n-1]
	return x
}

// Stack using slice
type Stack []int

func (s *Stack) Push(v int) { *s = append(*s, v) }
func (s *Stack) Pop() int {
	old := *s
	n := len(old)
	v := old[n-1]
	*s = old[:n-1]
	return v
}
func (s Stack) Peek() int    { return s[len(s)-1] }
func (s Stack) IsEmpty() bool { return len(s) == 0 }

// Queue using slice (use a proper deque for performance)
type Queue []int

func (q *Queue) Enqueue(v int) { *q = append(*q, v) }
func (q *Queue) Dequeue() int {
	v := (*q)[0]
	*q = (*q)[1:]
	return v
}
func (q Queue) IsEmpty() bool { return len(q) == 0 }

// Union-Find
type UnionFind struct {
	parent, rank []int
	components   int
}

func NewUnionFind(n int) *UnionFind {
	parent := make([]int, n)
	for i := range parent { parent[i] = i }
	return &UnionFind{parent, make([]int, n), n}
}

func (uf *UnionFind) Find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.Find(uf.parent[x])
	}
	return uf.parent[x]
}

func (uf *UnionFind) Union(x, y int) bool {
	px, py := uf.Find(x), uf.Find(y)
	if px == py { return false }
	if uf.rank[px] < uf.rank[py] { px, py = py, px }
	uf.parent[py] = px
	if uf.rank[px] == uf.rank[py] { uf.rank[px]++ }
	uf.components--
	return true
}

// ============================================================
// UTILITY FUNCTIONS
// ============================================================

func abs(x int) int {
	if x < 0 { return -x }
	return x
}

func minInt(a, b int) int {
	if a < b { return a }
	return b
}

func maxInt(a, b int) int {
	if a > b { return a }
	return b
}

// Build adjacency list from edge list
func buildAdj(n int, edges [][2]int) [][]int {
	adj := make([][]int, n)
	for _, e := range edges {
		adj[e[0]] = append(adj[e[0]], e[1])
		adj[e[1]] = append(adj[e[1]], e[0]) // undirected
	}
	return adj
}

// 4-directional grid neighbors
var dirs4 = [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}

// 8-directional grid neighbors
var dirs8 = [][2]int{{0,1},{0,-1},{1,0},{-1,0},{1,1},{1,-1},{-1,1},{-1,-1}}
