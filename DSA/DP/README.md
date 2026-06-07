# Dynamic Programming — Problem List

## Core Patterns
1. 1D DP (fibonacci-style, decisions at each step)
2. 2D DP (grid, two strings, knapsack)
3. Knapsack (include/exclude decisions)
4. LCS/LIS (subsequence problems)
5. Interval DP (merge on subarray range)
6. DP on strings

---

## Must-Solve Problems

### 1D DP
| # | Problem | LeetCode | Difficulty | State | Transition |
|---|---------|----------|-----------|-------|-----------|
| 1 | Climbing Stairs | 70 | Easy | dp[i] = ways to reach step i | dp[i] = dp[i-1] + dp[i-2] |
| 2 | House Robber | 198 | Medium | dp[i] = max money from first i | dp[i] = max(dp[i-1], dp[i-2]+nums[i]) |
| 3 | House Robber II (circular) | 213 | Medium | same | run twice: [0..n-2] and [1..n-1] |
| 4 | Coin Change | 322 | Medium | dp[amount] = min coins | dp[a] = 1 + min(dp[a-coin]) |
| 5 | Word Break | 139 | Medium | dp[i] = can segment s[:i] | dp[i] = dp[j] && s[j:i] in dict |

### 2D DP (Grid)
| # | Problem | LeetCode | Difficulty | State | Transition |
|---|---------|----------|-----------|-------|-----------|
| 6 | Unique Paths | 62 | Medium | dp[r][c] = paths to (r,c) | dp[r][c] = dp[r-1][c] + dp[r][c-1] |
| 7 | Minimum Path Sum | 64 | Medium | dp[r][c] = min cost to (r,c) | dp[r][c] = min(up,left) + grid[r][c] |
| 8 | Maximal Square | 221 | Medium | dp[r][c] = max square side ending here | min(left, up, diagonal)+1 if '1' |

### LCS / LIS (Subsequences)
| # | Problem | LeetCode | Difficulty | State | Transition |
|---|---------|----------|-----------|-------|-----------|
| 9 | Longest Common Subsequence | 1143 | Medium | dp[i][j] = LCS of s1[:i] s2[:j] | match: 1+dp[i-1][j-1], else max(dp[i-1][j],dp[i][j-1]) |
| 10 | Longest Increasing Subsequence | 300 | Medium | dp[i] = LIS ending at i | dp[i] = 1 + max(dp[j]) where nums[j] < nums[i] |
| 11 | Edit Distance | 72 | Hard | dp[i][j] = edits for s1[:i]→s2[:j] | match: dp[i-1][j-1], else 1+min(insert,delete,replace) |
| 12 | Distinct Subsequences | 115 | Hard | dp[i][j] = ways to form t[:j] from s[:i] | complex |

### Knapsack
| # | Problem | LeetCode | Difficulty | State |
|---|---------|----------|-----------|-------|
| 13 | 0/1 Knapsack | classic | Medium | dp[i][w] = max value with i items, weight w |
| 14 | Partition Equal Subset Sum | 416 | Medium | can we pick subset summing to total/2? |
| 15 | Target Sum | 494 | Medium | count subsets with given sum |
| 16 | Coin Change 2 (combinations) | 518 | Medium | dp[amount] = number of ways |
| 17 | Last Stone Weight II | 1049 | Medium | partition to minimize difference |

### Interval DP
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 18 | Burst Balloons | 312 | Hard | think "last balloon to burst" |
| 19 | Palindromic Substrings | 647 | Medium | expand from center OR dp[i][j] |
| 20 | Longest Palindromic Substring | 5 | Medium | expand from center |
| 21 | Stone Game | 877 | Medium | dp[i][j] = max score diff for s[i..j] |

---

## Go Solution Templates

```go
package dp

// Problem: Coin Change (minimum coins)
// Classic unbounded knapsack
// Time: O(amount × coins), Space: O(amount)
func coinChange(coins []int, amount int) int {
    dp := make([]int, amount+1)
    for i := 1; i <= amount; i++ { dp[i] = amount + 1 } // infinity
    
    for a := 1; a <= amount; a++ {
        for _, coin := range coins {
            if coin <= a {
                dp[a] = min(dp[a], 1+dp[a-coin])
            }
        }
    }
    if dp[amount] > amount { return -1 }
    return dp[amount]
}

func min(a, b int) int { if a < b { return a }; return b }

// Problem: Longest Common Subsequence
// Time: O(M×N), Space: O(M×N) — can optimize to O(min(M,N))
func longestCommonSubsequence(text1, text2 string) int {
    m, n := len(text1), len(text2)
    dp := make([][]int, m+1)
    for i := range dp { dp[i] = make([]int, n+1) }
    
    for i := 1; i <= m; i++ {
        for j := 1; j <= n; j++ {
            if text1[i-1] == text2[j-1] {
                dp[i][j] = 1 + dp[i-1][j-1]
            } else {
                dp[i][j] = max(dp[i-1][j], dp[i][j-1])
            }
        }
    }
    return dp[m][n]
}

func max(a, b int) int { if a > b { return a }; return b }

// Problem: Word Break
// Time: O(N² × M) where M = avg word length for substring check
func wordBreak(s string, wordDict []string) bool {
    wordSet := make(map[string]bool)
    for _, w := range wordDict { wordSet[w] = true }
    
    n := len(s)
    dp := make([]bool, n+1)
    dp[0] = true // empty string is always breakable
    
    for i := 1; i <= n; i++ {
        for j := 0; j < i; j++ {
            if dp[j] && wordSet[s[j:i]] {
                dp[i] = true
                break
            }
        }
    }
    return dp[n]
}

// Problem: Longest Increasing Subsequence
// O(N²) DP version (memorize, then learn O(N log N) patience sort)
func lengthOfLIS(nums []int) int {
    n := len(nums)
    dp := make([]int, n)
    for i := range dp { dp[i] = 1 } // LIS ending at i = at least 1
    
    best := 1
    for i := 1; i < n; i++ {
        for j := 0; j < i; j++ {
            if nums[j] < nums[i] && dp[j]+1 > dp[i] {
                dp[i] = dp[j] + 1
            }
        }
        if dp[i] > best { best = dp[i] }
    }
    return best
}

// Partition Equal Subset Sum (0/1 Knapsack variant)
// Time: O(N × sum), Space: O(sum) — 1D optimization
func canPartition(nums []int) bool {
    sum := 0
    for _, n := range nums { sum += n }
    if sum%2 != 0 { return false }
    
    target := sum / 2
    dp := make([]bool, target+1)
    dp[0] = true
    
    for _, num := range nums {
        // Iterate right to left to avoid using same element twice
        for j := target; j >= num; j-- {
            dp[j] = dp[j] || dp[j-num]
        }
    }
    return dp[target]
}
```

## DP Problem-Solving Framework
```
Step 1: Define state — dp[i] means what?
Step 2: Define base case — dp[0] = ? dp[1] = ?
Step 3: Transition — dp[i] in terms of dp[i-1], dp[i-2], etc.
Step 4: Answer — dp[n], max(dp), etc.

Always ask: "What decision do I make at each step?"
Always ask: "What information do I need from previous states?"
```
