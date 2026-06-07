# Graphs — Problem List

## Core Patterns
1. BFS (shortest path, level-by-level)
2. DFS (cycle detection, connected components, topological sort)
3. Topological Sort (Kahn's BFS or DFS)
4. Union-Find (connected components, cycle detection)
5. Dijkstra (weighted shortest path)
6. Bellman-Ford (negative weights)

---

## Must-Solve Problems

### BFS / DFS Grid Problems
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 1 | Number of Islands | 200 | Medium | DFS/BFS, mark visited, count components |
| 2 | Max Area of Island | 695 | Medium | DFS, return count of cells |
| 3 | Rotting Oranges | 994 | Medium | BFS from all rotten simultaneously |
| 4 | Walls and Gates | 286 | Medium | BFS from all gates simultaneously |
| 5 | Pacific Atlantic Water Flow | 417 | Medium | BFS from both oceans, find intersection |

### BFS Shortest Path
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 6 | Shortest Path in Binary Matrix | 1091 | Medium | BFS on grid, 8 directions |
| 7 | Word Ladder | 127 | Hard | BFS, change each char, check if valid word |
| 8 | Open the Lock | 752 | Medium | BFS on state space |
| 9 | Minimum Knight Moves | 1197 | Medium | BFS with 8 knight moves |

### Topological Sort
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 10 | Course Schedule | 207 | Medium | detect cycle in DAG (DFS color or Kahn's) |
| 11 | Course Schedule II | 210 | Medium | return topological order |
| 12 | Alien Dictionary | 269 | Hard | derive edges from adjacent words, topo sort |
| 13 | Find Order of Characters | custom | Medium | same as alien dictionary |

### Union-Find
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 14 | Number of Connected Components | 323 | Medium | union by rank, path compression |
| 15 | Redundant Connection | 684 | Medium | adding edge creates cycle if already same component |
| 16 | Accounts Merge | 721 | Medium | union emails, group by root |
| 17 | Smallest String with Swaps | 1202 | Medium | union swappable positions, sort within components |

### Weighted Shortest Path
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 18 | Network Delay Time | 743 | Medium | Dijkstra, return max distance |
| 19 | Cheapest Flights within K Stops | 787 | Medium | Bellman-Ford (K+1 rounds) or Dijkstra with stops |
| 20 | Path with Minimum Effort | 1631 | Medium | Dijkstra on max-edge-in-path |

---

## Go Solution Templates

```go
package graphs

// BFS — Shortest Path Template (memorize this pattern)
func bfsShortestPath(grid [][]int, start, end [2]int) int {
    rows, cols := len(grid), len(grid[0])
    dirs := [][2]int{{0,1},{0,-1},{1,0},{-1,0}}
    
    type Point struct{ r, c int }
    queue := []Point{{start[0], start[1]}}
    visited := make([][]bool, rows)
    for i := range visited { visited[i] = make([]bool, cols) }
    visited[start[0]][start[1]] = true
    dist := 0
    
    for len(queue) > 0 {
        size := len(queue)
        for i := 0; i < size; i++ {
            cur := queue[0]; queue = queue[1:]
            if cur.r == end[0] && cur.c == end[1] { return dist }
            
            for _, d := range dirs {
                nr, nc := cur.r+d[0], cur.c+d[1]
                if nr >= 0 && nr < rows && nc >= 0 && nc < cols && 
                   !visited[nr][nc] && grid[nr][nc] == 0 {
                    visited[nr][nc] = true
                    queue = append(queue, Point{nr, nc})
                }
            }
        }
        dist++
    }
    return -1
}

// Topological Sort — Kahn's Algorithm (BFS)
// Returns nil if cycle detected
func topoSort(numNodes int, edges [][2]int) []int {
    adj := make([][]int, numNodes)
    inDegree := make([]int, numNodes)
    
    for _, e := range edges {
        adj[e[0]] = append(adj[e[0]], e[1])
        inDegree[e[1]]++
    }
    
    queue := []int{}
    for i := 0; i < numNodes; i++ {
        if inDegree[i] == 0 { queue = append(queue, i) }
    }
    
    result := []int{}
    for len(queue) > 0 {
        node := queue[0]; queue = queue[1:]
        result = append(result, node)
        for _, neighbor := range adj[node] {
            inDegree[neighbor]--
            if inDegree[neighbor] == 0 { queue = append(queue, neighbor) }
        }
    }
    
    if len(result) != numNodes { return nil } // cycle detected
    return result
}

// Union-Find with Path Compression + Union by Rank
type UnionFind struct {
    parent []int
    rank   []int
}

func NewUnionFind(n int) *UnionFind {
    parent := make([]int, n)
    rank := make([]int, n)
    for i := range parent { parent[i] = i }
    return &UnionFind{parent, rank}
}

func (uf *UnionFind) Find(x int) int {
    if uf.parent[x] != x {
        uf.parent[x] = uf.Find(uf.parent[x]) // path compression
    }
    return uf.parent[x]
}

func (uf *UnionFind) Union(x, y int) bool {
    px, py := uf.Find(x), uf.Find(y)
    if px == py { return false } // already same component
    if uf.rank[px] < uf.rank[py] { px, py = py, px }
    uf.parent[py] = px
    if uf.rank[px] == uf.rank[py] { uf.rank[px]++ }
    return true
}

// Dijkstra's Algorithm
import "container/heap"

type Edge struct{ to, cost int }
type Item struct{ node, dist int }
type PQ []Item
func (pq PQ) Len() int { return len(pq) }
func (pq PQ) Less(i, j int) bool { return pq[i].dist < pq[j].dist }
func (pq PQ) Swap(i, j int) { pq[i], pq[j] = pq[j], pq[i] }
func (pq *PQ) Push(x interface{}) { *pq = append(*pq, x.(Item)) }
func (pq *PQ) Pop() interface{} { old := *pq; n := len(old); x := old[n-1]; *pq = old[:n-1]; return x }

func dijkstra(n int, adj [][]Edge, src int) []int {
    dist := make([]int, n)
    for i := range dist { dist[i] = 1<<31 - 1 }
    dist[src] = 0
    
    pq := &PQ{{src, 0}}
    heap.Init(pq)
    
    for pq.Len() > 0 {
        item := heap.Pop(pq).(Item)
        if item.dist > dist[item.node] { continue } // stale entry
        
        for _, e := range adj[item.node] {
            newDist := dist[item.node] + e.cost
            if newDist < dist[e.to] {
                dist[e.to] = newDist
                heap.Push(pq, Item{e.to, newDist})
            }
        }
    }
    return dist
}
```
