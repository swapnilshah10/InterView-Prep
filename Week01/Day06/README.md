# Week 01 Day 06 — Go Packages/Modules + Hard String Problem
**Date:** 2026-06-13 (Saturday) — Extended session
**Time Budget:** 4.5 hours

---

## Schedule
| Time | Activity |
|------|----------|
| 0:00 - 1:30 | DSA: Valid Parentheses + Minimum Window Substring |
| 1:30 - 3:00 | Go: Packages, modules, project structure |
| 3:00 - 4:00 | System Design reading: CAP Theorem intro |
| 4:00 - 4:30 | Applications research: identify 5 target companies, find JDs |

---

## DSA Block (1.5 hours)

### Problem 1: Valid Parentheses (#20) — 30 min (Easy but test for edge cases)
```go
func isValid(s string) bool {
    stack := []rune{}
    pairs := map[rune]rune{')': '(', '}': '{', ']': '['}
    for _, c := range s {
        if c == '(' || c == '{' || c == '[' {
            stack = append(stack, c)
        } else {
            if len(stack) == 0 || stack[len(stack)-1] != pairs[c] {
                return false
            }
            stack = stack[:len(stack)-1]  // pop
        }
    }
    return len(stack) == 0
}
```
Edge cases: empty string (return true), only closing brackets, interleaved invalid.

### Problem 2: Minimum Window Substring (#76) — 60 min (HARD — asked at Razorpay, Meesho)
**Two pointer sliding window with frequency maps:**
```
need = frequency map of t
window = frequency map of current window
formed = number of unique chars in window matching need count
required = len(unique chars in t)

right pointer expands the window
when formed == required: try to shrink from left
track minimum window seen
```
**Approach:**
```go
func minWindow(s string, t string) string {
    if len(s) == 0 || len(t) == 0 { return "" }
    need := make(map[byte]int)
    for i := 0; i < len(t); i++ { need[t[i]]++ }
    
    required := len(need)
    left, right := 0, 0
    formed := 0
    window := make(map[byte]int)
    ans := [3]int{-1, 0, 0}  // {window_len, left, right}
    
    for right < len(s) {
        c := s[right]
        window[c]++
        if need[c] > 0 && window[c] == need[c] { formed++ }
        
        for left <= right && formed == required {
            if ans[0] == -1 || right-left+1 < ans[0] {
                ans = [3]int{right - left + 1, left, right}
            }
            window[s[left]]--
            if need[s[left]] > 0 && window[s[left]] < need[s[left]] { formed-- }
            left++
        }
        right++
    }
    if ans[0] == -1 { return "" }
    return s[ans[1] : ans[2]+1]
}
```
**Don't memorize — understand the pattern:** expand right until valid, contract left to minimize, track best.

---

## Go Block (1.5 hours)

### Go Modules — Essential for any Go project
```bash
# Initialize a module
go mod init github.com/swapnilshah/interview-prep

# Add a dependency
go get github.com/redis/go-redis/v9

# go.mod tracks dependencies, go.sum has checksums
# Commit both files — they're like pom.xml + lock file combined
```

### Go Project Structure (standard layout for services)
```
myservice/
├── cmd/
│   └── server/
│       └── main.go          # entry point — keep tiny
├── internal/
│   ├── handler/             # HTTP handlers
│   ├── service/             # business logic
│   ├── repository/          # database access
│   └── model/               # domain types
├── pkg/
│   └── ratelimiter/         # reusable packages
├── config/
│   └── config.go
├── go.mod
└── go.sum
```
**internal/ is key:** packages inside internal/ cannot be imported by code outside this module. This enforces encapsulation — same idea as package-private in Java.

### Visibility Rules
```go
// Package-level: anything starting uppercase is exported
type PublicType struct{}    // exported — visible outside package
type privateType struct{}   // unexported — only within package

func PublicFunc() {}        // exported
func privateFunc() {}       // unexported

// Same for struct fields
type Config struct {
    Host     string  // exported — JSON/YAML can marshal this
    password string  // unexported — stays internal
}
```

---

## System Design Reading (1 hour)
Read: "CAP Theorem" — https://www.ibm.com/topics/cap-theorem
Key concepts:
- Consistency: every read gets the most recent write
- Availability: every request gets a response (not necessarily latest)
- Partition Tolerance: system works despite network partition
- **For fintech (your domain):** Payments choose CP (consistency over availability). Your BlinkX order system almost certainly chose CP — a user must not see a wrong balance.

---

## Applications Research (30 min)
Find current JDs for:
1. Zepto — Backend Engineer (Go) on LinkedIn/Instahyre
2. Razorpay — Software Engineer 2 on Razorpay careers
3. Groww — Backend Engineer on Cutshort
4. Meesho — SDE-2 Backend on Meesho careers
5. CRED — Backend Engineer on LinkedIn

Save JD links in `Applications/tracker.md`
