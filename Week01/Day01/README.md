# Week 01 Day 01 — Go Setup + Arrays Foundation
**Date:** 2026-06-08 (Monday)
**Time Budget:** 2.5 hours

---

## Schedule
| Time | Activity |
|------|----------|
| 0:00 - 1:00 | DSA: Two Sum + Best Time to Buy Stock |
| 1:00 - 2:00 | Go: Environment setup + syntax fundamentals |
| 2:00 - 2:30 | Reading: Go Tour — Basics section |

---

## DSA Block (1 hour)

### Problem 1: Two Sum (#1) — 20 min
**Approach:** HashMap — one pass
```
For each num at index i:
  complement = target - num
  if complement in map: return [map[complement], i]
  else: map[num] = i
```
**Java solution:** Use HashMap<Integer, Integer>
**Go solution:** Use map[int]int
**Time:** O(n) | **Space:** O(n)

Write this in Go. This is your first Go program that solves a real problem.

### Problem 2: Best Time to Buy & Sell Stock (#121) — 20 min
**Approach:** Track min_price and max_profit in single pass
```
min_price = INT_MAX
for each price:
  min_price = min(min_price, price)
  max_profit = max(max_profit, price - min_price)
```
**Time:** O(n) | **Space:** O(1)

### Review + Notes — 20 min
- Write down the pattern name for each problem
- Note which Go syntax tripped you up

---

## Go Block (1 hour)

### Setup (15 min)
```bash
# Verify Go installation
go version   # should be 1.22+

# Create your Go workspace
mkdir -p ~/Desktop/InterVIewPrep/Go/01_basics
cd ~/Desktop/InterVIewPrep/Go/01_basics
go mod init github.com/swapnil/go-prep
```

### Core Syntax to Learn (45 min)

**Variables — 3 ways (Java dev gotchas):**
```go
var x int = 10       // explicit type
var y = 10           // type inferred
z := 10              // short declaration — only inside functions
```

**Functions — multiple return values (no Java equivalent):**
```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("division by zero")
    }
    return a / b, nil
}
// Always check the error — this is Go idiom
result, err := divide(10, 2)
if err != nil {
    log.Fatal(err)
}
```

**Defer (critical for interviews):**
```go
func readFile(path string) error {
    f, err := os.Open(path)
    if err != nil { return err }
    defer f.Close()  // runs when function returns, regardless of how
    // ... read file
}
```
Interviewers ask: "What order do multiple defers run in?" Answer: LIFO (last in, first out).

**Structs (Go's answer to classes):**
```go
type Order struct {
    ID       string
    Amount   float64
    Status   string
}

// Method on struct (like Java method, but explicit receiver)
func (o *Order) Complete() {
    o.Status = "COMPLETED"
}

// Usage
order := &Order{ID: "ORD001", Amount: 1500.50, Status: "PENDING"}
order.Complete()
```

**Key differences from Java:**
- No `new` keyword needed (use `&StructName{}` for pointer)
- No `null` — Go has `nil` for pointers/slices/maps/channels
- No classes, only structs with methods
- No inheritance, only composition + interfaces
- Exported names start with capital letter (public), lowercase = package-private

---

## Reading Block (30 min)
Go Tour: https://tour.golang.org/basics/1
Complete sections: Packages, Imports, Functions, Variables, Basic Types, Zero Values, Type Conversions

**Key insight to internalize today:**
In Go, the zero value of int is 0, bool is false, string is "". There is no null pointer exception class of bugs if you use value types. This is intentional design.

---

## Tomorrow's Preview
Day 02: Structs deep-dive + methods + pointers. Go's pointer model is simpler than C but different from Java — interviewers test this.
