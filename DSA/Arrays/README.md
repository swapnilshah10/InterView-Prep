# Arrays & Two Pointers — Problem List

## Core Patterns
1. Two Pointers (opposite ends)
2. Sliding Window
3. Prefix Sum
4. Kadane's Algorithm
5. Binary Search on answer

---

## Must-Solve Problems (All in Go)

### Two Pointers
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 1 | Two Sum (sorted) | 167 | Easy | L+R pointers, move based on sum |
| 2 | 3Sum | 15 | Medium | Sort, fix one, two-pointer on rest |
| 3 | Container with Most Water | 11 | Medium | Move shorter pointer inward |
| 4 | Trapping Rain Water | 42 | Hard | Max left + max right arrays, or two pointers |
| 5 | Remove Duplicates from Sorted Array | 26 | Easy | Slow/fast pointer |

### Sliding Window
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 6 | Longest Substring Without Repeating | 3 | Medium | char → last_index map, shrink left |
| 7 | Minimum Window Substring | 76 | Hard | char count, expand right, shrink left |
| 8 | Maximum Sum Subarray of Size K | custom | Easy | fixed window sum |
| 9 | Fruits into Baskets | 904 | Medium | max 2 distinct values in window |
| 10 | Longest Repeating Character Replacement | 424 | Medium | window - max_count <= k |

### Prefix Sum
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 11 | Subarray Sum Equals K | 560 | Medium | prefix_sum - k in hashmap |
| 12 | Product of Array Except Self | 238 | Medium | left products × right products |
| 13 | Range Sum Query - Immutable | 303 | Easy | prefix[i] - prefix[j] |
| 14 | Continuous Subarray Sum | 523 | Medium | prefix_sum % k in hashmap |

### Kadane's Algorithm
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 15 | Maximum Subarray | 53 | Medium | max(current, current + prev_max) |
| 16 | Maximum Product Subarray | 152 | Medium | track min and max (negatives flip) |
| 17 | Best Time to Buy and Sell Stock | 121 | Easy | min_price so far, max_profit |
| 18 | Best Time to Buy and Sell Stock II | 122 | Medium | sum all positive diffs |

### Binary Search
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 19 | Binary Search | 704 | Easy | lo, hi, mid pattern |
| 20 | Search in Rotated Sorted Array | 33 | Medium | find which half is sorted |
| 21 | Find Minimum in Rotated Sorted Array | 153 | Medium | compare mid to right |
| 22 | Koko Eating Bananas | 875 | Medium | binary search on answer |
| 23 | Median of Two Sorted Arrays | 4 | Hard | binary search on partition |

### Matrix
| # | Problem | LeetCode | Difficulty | Key Insight |
|---|---------|----------|-----------|-------------|
| 24 | Spiral Matrix | 54 | Medium | 4 boundaries, shrink |
| 25 | Rotate Image | 48 | Medium | transpose + reverse rows |
| 26 | Set Matrix Zeroes | 73 | Medium | use first row/col as markers |
| 27 | Search a 2D Matrix II | 240 | Medium | start top-right, go left/down |

---

## Go Solution Template

```go
package arrays

// Problem: Two Sum (sorted array)
// Input: sorted nums, target
// Output: 1-indexed [left, right]
// Time: O(N), Space: O(1)
func twoSumSorted(nums []int, target int) []int {
    lo, hi := 0, len(nums)-1
    for lo < hi {
        sum := nums[lo] + nums[hi]
        if sum == target {
            return []int{lo + 1, hi + 1}
        } else if sum < target {
            lo++
        } else {
            hi--
        }
    }
    return nil
}

// Problem: Longest Substring Without Repeating Characters
// Time: O(N), Space: O(min(N, M)) where M = charset size
func lengthOfLongestSubstring(s string) int {
    charIndex := make(map[byte]int) // char → last seen index
    maxLen := 0
    left := 0
    
    for right := 0; right < len(s); right++ {
        if idx, ok := charIndex[s[right]]; ok && idx >= left {
            left = idx + 1 // shrink window past duplicate
        }
        charIndex[s[right]] = right
        if right-left+1 > maxLen {
            maxLen = right - left + 1
        }
    }
    return maxLen
}

// Problem: Subarray Sum Equals K
// Time: O(N), Space: O(N)
func subarraySum(nums []int, k int) int {
    count := 0
    prefixSum := 0
    // prefix_sum → frequency of that prefix sum
    freq := map[int]int{0: 1} // empty prefix has sum 0
    
    for _, num := range nums {
        prefixSum += num
        // if (prefixSum - k) exists as a previous prefix sum,
        // the subarray between that prefix and current = k
        count += freq[prefixSum-k]
        freq[prefixSum]++
    }
    return count
}

// Problem: Trapping Rain Water
// Time: O(N), Space: O(1) — two pointer approach
func trap(height []int) int {
    lo, hi := 0, len(height)-1
    maxLeft, maxRight := 0, 0
    water := 0
    
    for lo < hi {
        if height[lo] < height[hi] {
            if height[lo] >= maxLeft {
                maxLeft = height[lo]
            } else {
                water += maxLeft - height[lo]
            }
            lo++
        } else {
            if height[hi] >= maxRight {
                maxRight = height[hi]
            } else {
                water += maxRight - height[hi]
            }
            hi--
        }
    }
    return water
}
```

## Common Mistakes

1. **Off-by-one in sliding window:** window size = right - left + 1 (not right - left)
2. **Forgetting to handle empty/single element:** always test edge cases
3. **Integer overflow in product problems:** use int64 in Go when multiplying
4. **Two sum assuming sorted:** use hashmap for unsorted, two pointers for sorted
5. **Binary search infinite loop:** ensure lo/hi converges — use `lo <= hi` for exact search, `lo < hi` for boundary search
