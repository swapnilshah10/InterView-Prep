# Week 01 Day 05 — Go Error Handling + Sliding Window
**Date:** 2026-06-12 (Friday)
**Time Budget:** 2.5 hours

---

## Schedule
| Time | Activity |
|------|----------|
| 0:00 - 1:00 | DSA: Longest Substring Without Repeating + Group Anagrams |
| 1:00 - 2:00 | Go: Error handling, custom errors, panic/recover |
| 2:00 - 2:30 | Go Blog: Error handling patterns |

---

## DSA Block (1 hour)

### Problem 1: Longest Substring Without Repeating Characters (#3) — 30 min
**Sliding window pattern — YOUR RATE LIMITER USES THIS SAME IDEA.**
When interviewers ask about your rate limiter, connect it to this pattern.
```go
func lengthOfLongestSubstring(s string) int {
    charIndex := make(map[byte]int)
    maxLen, left := 0, 0
    for right := 0; right < len(s); right++ {
        if idx, ok := charIndex[s[right]]; ok && idx >= left {
            left = idx + 1  // shrink window
        }
        charIndex[s[right]] = right
        if right-left+1 > maxLen {
            maxLen = right - left + 1
        }
    }
    return maxLen
}
```
Time: O(n) | Space: O(min(n, alphabet_size))

### Problem 2: Group Anagrams (#49) — 30 min
```go
func groupAnagrams(strs []string) [][]string {
    groups := make(map[string][]string)
    for _, s := range strs {
        // Sort the string to get a canonical key
        b := []byte(s)
        sort.Slice(b, func(i, j int) bool { return b[i] < b[j] })
        key := string(b)
        groups[key] = append(groups[key], s)
    }
    result := make([][]string, 0, len(groups))
    for _, v := range groups {
        result = append(result, v)
    }
    return result
}
```

---

## Go Block (1 hour)

### Error Handling — Go's Explicit Style
```go
// Go has no exceptions. Errors are values. Always check them.

// The error interface
type error interface {
    Error() string
}

// Creating errors
err1 := errors.New("something went wrong")
err2 := fmt.Errorf("order %s failed: %w", orderID, err1)  // wrapping

// Custom error types (used for type-checking errors)
type ValidationError struct {
    Field   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed on %s: %s", e.Field, e.Message)
}

// Checking error types
var valErr *ValidationError
if errors.As(err, &valErr) {
    // handle validation error specifically
    fmt.Println("Bad field:", valErr.Field)
}

// Checking sentinel errors
var ErrNotFound = errors.New("not found")
if errors.Is(err, ErrNotFound) {
    // handle not found
}
```

**This pattern maps directly to your JM Financial work:** your Kafka consumer probably needed to distinguish between transient errors (retry) and permanent errors (DLQ). In Go, you'd use custom error types for this.

### Panic and Recover
```go
// panic is for unrecoverable errors — like assert(false) in Java
// Do NOT use panic for normal error flow

// recover() catches panics — use ONLY in defer
func safeExecute(f func()) (err error) {
    defer func() {
        if r := recover(); r != nil {
            err = fmt.Errorf("recovered from panic: %v", r)
        }
    }()
    f()
    return nil
}

// Real use case: HTTP middleware that catches panics from handlers
func panicMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        defer func() {
            if err := recover(); err != nil {
                log.Printf("panic: %v", err)
                http.Error(w, "Internal Server Error", 500)
            }
        }()
        next.ServeHTTP(w, r)
    })
}
```

### Exercise
Write `Go/01_basics/custom_errors.go`:
- Define `OrderError`, `PaymentError`, `ValidationError` types
- Write a function `processOrder` that returns different error types
- Write a caller that uses `errors.As` to handle each type differently

---

## Reading Block (30 min)
Go Blog: "Error handling and Go" — https://go.dev/blog/error-handling-and-go
Go Blog: "Working with Errors in Go 1.13" — https://go.dev/blog/go1.13-errors
