# Week 01 Day 04 — Go Slices/Maps Internals + Strings
**Date:** 2026-06-11 (Thursday)
**Time Budget:** 2.5 hours

---

## Schedule
| Time | Activity |
|------|----------|
| 0:00 - 1:00 | DSA: Valid Anagram + Longest Common Prefix |
| 1:00 - 2:00 | Go: Slices internals, maps, range |
| 2:00 - 2:30 | Reading: TGL Book Ch 3-4 |

---

## DSA Block (1 hour)

### Problem 1: Valid Anagram (#242) — 20 min
Two approaches — know both:
1. Sort both strings, compare O(n log n)
2. Frequency map O(n) — preferred
```go
func isAnagram(s string, t string) bool {
    if len(s) != len(t) { return false }
    count := make(map[rune]int)
    for _, c := range s { count[c]++ }
    for _, c := range t {
        count[c]--
        if count[c] < 0 { return false }
    }
    return true
}
```
Note: `range` over a string in Go gives runes (Unicode code points), not bytes. This matters for Unicode strings.

### Problem 2: Longest Common Prefix (#14) — 20 min
**Vertical scan approach:**
```
Take first string as candidate prefix
For each char position i in first string:
  For each other string:
    if i >= len(string) or string[i] != firstString[i]:
      return firstString[0:i]
return firstString
```

### Word Frequency Counter (30 min — important Go practice)
Write a Go program that counts word frequency in a string:
```go
func wordFrequency(text string) map[string]int {
    freq := make(map[string]int)
    words := strings.Fields(text)  // splits on whitespace
    for _, word := range words {
        word = strings.ToLower(word)
        freq[word]++
    }
    return freq
}
```

---

## Go Block (1 hour)

### Slice Internals (CRITICAL — interviewed frequently)
```go
// A slice is a struct: {pointer, length, capacity}
s := make([]int, 3, 5)  // len=3, cap=5

// Append — may or may not allocate new backing array
s = append(s, 4)  // len=4, cap=5, same backing array
s = append(s, 5)  // len=5, cap=5, same backing array
s = append(s, 6)  // len=6, cap=10 (doubled!), NEW backing array

// GOTCHA — slice sharing the same backing array
a := []int{1, 2, 3, 4, 5}
b := a[1:3]  // b = [2, 3], shares backing array with a
b[0] = 99
fmt.Println(a)  // [1, 99, 3, 4, 5] — a is modified!

// Fix: use copy
b = make([]int, 2)
copy(b, a[1:3])  // b is now independent
```

**Interview question asked at Meesho:** "Explain what happens when you append to a slice beyond its capacity."
**Answer:** Go allocates a new backing array (typically doubles capacity), copies existing elements, appends new element. The old backing array is garbage collected if no other references exist.

### Maps in Go
```go
// Declare and initialize
m := make(map[string]int)
m["orders"] = 100

// Map literal
cache := map[string][]string{
    "user:1": {"order:1", "order:2"},
}

// Safe access — always use two-value form
val, ok := m["nonexistent"]
if !ok {
    // key doesn't exist — val is zero value (0 for int)
}

// Delete
delete(m, "orders")

// Maps are NOT safe for concurrent access
// Use sync.Map or mutex + map for concurrent use
// (You built a Redis+Lua rate limiter at JM — same problem at Go level)
```

### Range — the Go for-each
```go
// Range over slice
for i, v := range []int{1, 2, 3} {
    fmt.Println(i, v)  // index, value
}

// Range over map (order is random — this trips up Java devs)
for key, val := range myMap {
    fmt.Println(key, val)
}

// Range over string — gives rune (Unicode), not byte
for i, r := range "hello" {
    fmt.Printf("%d: %c\n", i, r)
}
```

---

## Reading Block (30 min)
TGL Book Ch 3 (Basic Data Types) and Ch 4 (Composite Types)
Key focus: string immutability in Go, rune vs byte, slice header struct.
