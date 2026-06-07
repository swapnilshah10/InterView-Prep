# Strings — Problem List

## Core Patterns
1. Sliding window on characters
2. HashMap for character frequency
3. Two pointers
4. KMP / Z-algorithm (pattern matching)
5. Palindrome (expand from center)

## Must-Solve Problems

### Sliding Window
| # | Problem | LeetCode | Difficulty |
|---|---------|----------|-----------|
| 1 | Longest Substring Without Repeating | 3 | Medium |
| 2 | Minimum Window Substring | 76 | Hard |
| 3 | Permutation in String | 567 | Medium |
| 4 | Find All Anagrams | 438 | Medium |

### HashMap / Frequency
| # | Problem | LeetCode | Difficulty |
|---|---------|----------|-----------|
| 5 | Valid Anagram | 242 | Easy |
| 6 | Group Anagrams | 49 | Medium |
| 7 | Top K Frequent Words | 692 | Medium |
| 8 | First Unique Character | 387 | Easy |

### Palindrome
| # | Problem | LeetCode | Difficulty |
|---|---------|----------|-----------|
| 9 | Valid Palindrome | 125 | Easy |
| 10 | Longest Palindromic Substring | 5 | Medium |
| 11 | Palindromic Substrings | 647 | Medium |
| 12 | Palindrome Pairs | 336 | Hard |

### Manipulation
| # | Problem | LeetCode | Difficulty |
|---|---------|----------|-----------|
| 13 | Reverse Words in String | 151 | Medium |
| 14 | String to Integer (atoi) | 8 | Medium |
| 15 | Encode and Decode Strings | 271 | Medium |
| 16 | Zigzag Conversion | 6 | Medium |

---

## Go Templates

```go
// Minimum Window Substring — hard but pattern appears often
func minWindow(s, t string) string {
    need := make(map[byte]int)
    for i := 0; i < len(t); i++ { need[t[i]]++ }
    
    have, required := 0, len(need)
    window := make(map[byte]int)
    lo, minLen, minLo := 0, len(s)+1, 0
    
    for hi := 0; hi < len(s); hi++ {
        c := s[hi]
        window[c]++
        if need[c] > 0 && window[c] == need[c] { have++ }
        
        for have == required {
            if hi-lo+1 < minLen {
                minLen = hi - lo + 1
                minLo = lo
            }
            window[s[lo]]--
            if need[s[lo]] > 0 && window[s[lo]] < need[s[lo]] { have-- }
            lo++
        }
    }
    if minLen > len(s) { return "" }
    return s[minLo : minLo+minLen]
}

// Longest Palindromic Substring — expand from center
func longestPalindrome(s string) string {
    expand := func(l, r int) (int, int) {
        for l >= 0 && r < len(s) && s[l] == s[r] { l--; r++ }
        return l + 1, r - 1
    }
    
    start, end := 0, 0
    for i := 0; i < len(s); i++ {
        l1, r1 := expand(i, i)   // odd length
        l2, r2 := expand(i, i+1) // even length
        if r1-l1 > end-start { start, end = l1, r1 }
        if r2-l2 > end-start { start, end = l2, r2 }
    }
    return s[start : end+1]
}

// Group Anagrams
func groupAnagrams(strs []string) [][]string {
    groups := make(map[[26]int][]string)
    for _, s := range strs {
        var key [26]int
        for _, c := range s { key[c-'a']++ }
        groups[key] = append(groups[key], s)
    }
    result := make([][]string, 0, len(groups))
    for _, v := range groups { result = append(result, v) }
    return result
}
```
