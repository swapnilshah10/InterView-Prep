# Week 01 Checklist — Go Foundations + DSA Arrays/Strings
**Dates:** 2026-06-07 to 2026-06-13
**Theme:** Get Go syntax solid. Build DSA momentum with arrays and strings. These are the most common interview topics.

---

## Weekly Goals
- [ ] Complete Go Tour (tour.golang.org) — all sections
- [ ] Solve 12 LeetCode problems (arrays + strings)
- [ ] Write 3 Go programs from scratch (not copy-paste)
- [ ] Understand Go interfaces deeply (this trips up Java devs most)
- [ ] Read Chapters 1-4 of "The Go Programming Language" (Donovan & Kernighan)

---

## Day-by-Day Plan

| Day | DSA (1h) | Go (1h) | Reading (30min) |
|-----|----------|---------|-----------------|
| Mon Jun 08 | Arrays: Two Sum, Best Time to Buy Stock | Go syntax: variables, types, functions, defer | Go Tour: Basics |
| Tue Jun 09 | Arrays: Container with Most Water, 3Sum | Go: structs, methods, pointers | Go Tour: Methods & Interfaces |
| Wed Jun 10 | Arrays: Product of Array Except Self, Rotate Array | Go: interfaces, type assertions, embedding | TGL Book Ch 1-2 |
| Thu Jun 11 | Strings: Valid Anagram, Longest Common Prefix | Go: slices internals, maps, range | TGL Book Ch 3-4 |
| Fri Jun 12 | Strings: Longest Substring Without Repeating, Group Anagrams | Go: error handling patterns, custom errors | Go Blog: errors |
| Sat Jun 13 | Strings: Valid Parentheses, Minimum Window Substring | Go: packages, modules, go.mod, init() | Go Blog: packages |
| Sun Jun 14 | Review + Redo 2 problems without hints | Write rate limiter stub in Go | Review week's Go code |

---

## LeetCode Problems This Week

### Arrays (Easy/Medium)
- [ ] #1 Two Sum — HashMap approach
- [ ] #121 Best Time to Buy & Sell Stock — single pass
- [ ] #11 Container With Most Water — two pointers
- [ ] #15 3Sum — sort + two pointers (VERY common at Razorpay/Zepto)
- [ ] #238 Product of Array Except Self — prefix/suffix (no division)
- [ ] #189 Rotate Array — reverse trick

### Strings (Easy/Medium)
- [ ] #242 Valid Anagram — HashMap or sort
- [ ] #14 Longest Common Prefix — vertical scan
- [ ] #3 Longest Substring Without Repeating Characters — sliding window
- [ ] #49 Group Anagrams — sort key grouping
- [ ] #20 Valid Parentheses — stack
- [ ] #76 Minimum Window Substring — sliding window (Hard, but asked at Meesho/Razorpay)

---

## Go Programs to Write
1. `Go/01_basics/hello_interfaces.go` — Animal interface with Dog/Cat, method dispatch
2. `Go/01_basics/custom_errors.go` — Custom error types with wrapping
3. `Go/01_basics/slice_map_patterns.go` — Word frequency counter using maps + slices

---

## Interview Relevance
- Two Sum is asked in EVERY company's phone screen. Know it cold in Java AND Go.
- Sliding window (Longest Substring, Min Window) is the #1 pattern for Zepto/Meesho initial rounds.
- Go interfaces are the first thing Go interviewers test. Know the difference from Java interfaces.

---

## End-of-Week Self-Check
- [ ] Can explain Go interfaces vs Java interfaces without hesitation?
- [ ] Can solve Two Sum in Go in under 5 minutes?
- [ ] Can explain why Go has no classes but has methods?
- [ ] Can explain defer, panic, recover?
- [ ] Solved at least 10 of 12 problems without looking at solutions?
