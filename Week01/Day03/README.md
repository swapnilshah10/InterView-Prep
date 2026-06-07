# Week 01 Day 03 — Go Interfaces Deep Dive + Arrays (Prefix/Suffix)
**Date:** 2026-06-10 (Wednesday)
**Time Budget:** 2.5 hours

---

## Schedule
| Time | Activity |
|------|----------|
| 0:00 - 1:00 | DSA: Product of Array Except Self + Rotate Array |
| 1:00 - 2:00 | Go: Interfaces advanced, type assertions, embedding |
| 2:00 - 2:30 | Reading: TGL Book Ch 1-2 |

---

## DSA Block (1 hour)

### Problem 1: Product of Array Except Self (#238) — 30 min
**No division allowed. Asked at Meesho, Groww SDE-2 rounds.**
```
prefix[i] = product of all elements to the LEFT of i
suffix[i] = product of all elements to the RIGHT of i
answer[i] = prefix[i] * suffix[i]

Optimize: do it in O(1) extra space by building prefix into result array,
then multiply suffix on second pass.
```
**Code this in both Java and Go. The Go version should use slices, not arrays.**

### Problem 2: Rotate Array (#189) — 30 min
**Three reversal trick:**
```
Rotate right by k steps:
1. Reverse entire array
2. Reverse first k elements
3. Reverse remaining n-k elements
```
**Common mistake:** k can be > n. Always do k = k % n first.

---

## Go Block (1 hour)

### Advanced Interfaces

**Type assertion:**
```go
var i interface{} = "hello"

// Safe assertion — won't panic
s, ok := i.(string)
if ok {
    fmt.Println(s)  // "hello"
}

// Type switch — cleaner for multiple types
func describe(i interface{}) string {
    switch v := i.(type) {
    case int:
        return fmt.Sprintf("int: %d", v)
    case string:
        return fmt.Sprintf("string: %s", v)
    case []byte:
        return fmt.Sprintf("bytes: %d bytes", len(v))
    default:
        return fmt.Sprintf("unknown: %T", v)
    }
}
```

**Embedding — Go's composition over inheritance:**
```go
type Logger struct {
    prefix string
}

func (l *Logger) Log(msg string) {
    fmt.Printf("[%s] %s\n", l.prefix, msg)
}

type OrderService struct {
    Logger  // embedded — not a field name, just the type
    db *sql.DB
}

// OrderService automatically gets the Log method
// This is composition, not inheritance
svc := &OrderService{Logger: Logger{prefix: "ORDER"}}
svc.Log("order created")  // calls Logger.Log
```

**The io.Reader/io.Writer pattern (asked in Go interviews):**
```go
// These two interfaces are the foundation of Go's I/O
type Reader interface {
    Read(p []byte) (n int, err error)
}
type Writer interface {
    Write(p []byte) (n int, err error)
}

// Why this matters: anything can be a Reader — files, HTTP bodies,
// strings, network connections. Functions that take io.Reader work
// with ALL of them. This is Go's power.

func processBody(r io.Reader) {
    data, _ := io.ReadAll(r)
    // works whether r is a file, HTTP response, or bytes.Buffer
}
```

### Exercise
Write `Go/01_basics/embedding_demo.go`:
- Create a `BaseRepository` struct with `Connect()` and `Close()` methods
- Create `UserRepository` and `OrderRepository` that embed `BaseRepository`
- Both should have their own `FindByID(id string)` methods
- Show how embedding gives them the base methods for free

---

## Reading Block (30 min)
"The Go Programming Language" (Donovan & Kernighan) — Chapter 1: Tutorial, Chapter 2: Program Structure
PDF available at: https://www.gopl.io (buy it — best Go book)
Key focus: How Go programs are structured differently from Java. No main class, package-level vars, init().
