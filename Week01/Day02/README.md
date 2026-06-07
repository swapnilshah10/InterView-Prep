# Week 01 Day 02 — Go Structs/Pointers + Arrays (Two Pointers)
**Date:** 2026-06-09 (Tuesday)
**Time Budget:** 2.5 hours

---

## Schedule
| Time | Activity |
|------|----------|
| 0:00 - 1:00 | DSA: Container with Most Water + 3Sum |
| 1:00 - 2:00 | Go: Structs, methods, pointers |
| 2:00 - 2:30 | Go Tour: Methods section |

---

## DSA Block (1 hour)

### Problem 1: Container With Most Water (#11) — 25 min
**Pattern:** Two Pointers — one of the 5 most important patterns
```
left = 0, right = n-1
while left < right:
  area = min(height[left], height[right]) * (right - left)
  maxArea = max(maxArea, area)
  if height[left] < height[right]: left++
  else: right--
```
**Why move the shorter side?** Moving the taller side can only decrease width without gaining height.
This reasoning is what interviewers want to hear — not just the code.

### Problem 2: 3Sum (#15) — 35 min
**This is asked in Razorpay and Zepto first rounds.**
```
Sort the array
For i = 0 to n-3:
  skip duplicates: if i > 0 and nums[i] == nums[i-1]: continue
  left = i+1, right = n-1
  Two-pointer on the rest
  Handle duplicates when sum == 0
```
**Common mistake:** Not handling duplicates. Interviewers specifically check for this.
**Time:** O(n²) | **Space:** O(1) ignoring output

---

## Go Block (1 hour)

### Pointers in Go (Java devs always confused here)
```go
// Java: everything is a reference (objects)
// Go: explicit choice between value and pointer

// Value type — copy is made
func addTax(price float64) float64 {
    price *= 1.18  // modifies local copy only
    return price
}

// Pointer type — original is modified
func applyDiscount(price *float64, pct float64) {
    *price *= (1 - pct/100)  // dereference with *
}

price := 1000.0
applyDiscount(&price, 10)  // pass address with &
fmt.Println(price)  // 900.0
```

**When to use pointer receivers on methods:**
```go
type Account struct {
    Balance float64
}

// Use pointer receiver when:
// 1. You need to modify the struct
// 2. Struct is large (avoid copying)
func (a *Account) Deposit(amount float64) {
    a.Balance += amount  // modifies original
}

// Use value receiver when:
// 1. Struct is small and immutable
// 2. You want a copy (safer for concurrent access)
func (a Account) GetBalance() float64 {
    return a.Balance
}
```

### Interfaces (THE most important Go concept for interviews)
```go
// Go interface: implicit satisfaction (no "implements" keyword)
type PaymentGateway interface {
    Charge(amount float64) error
    Refund(txnID string) error
}

type RazorpayGateway struct {
    APIKey string
}

// RazorpayGateway automatically satisfies PaymentGateway
// if it has these methods — no declaration needed
func (r *RazorpayGateway) Charge(amount float64) error {
    // call razorpay API
    return nil
}

func (r *RazorpayGateway) Refund(txnID string) error {
    return nil
}

// Function accepts the interface — not the concrete type
func processPayment(gw PaymentGateway, amount float64) error {
    return gw.Charge(amount)
}
```

**Interview question:** "How is Go's interface different from Java's?"
**Answer:** Go uses structural (duck) typing — if a type has the methods, it satisfies the interface. No explicit declaration. This enables loose coupling and easier testing — you can define an interface in your package that existing types satisfy without modifying them.

### Exercise: Write this program
Create `Go/01_basics/payment_interface.go`:
- Define a `PaymentProcessor` interface with `Process(amount float64) (string, error)`
- Implement it with a `MockProcessor` struct (returns a fake txn ID)
- Implement it with a `UPIProcessor` struct (returns UPI ref)
- Write a function that takes the interface and calls Process

---

## Reading Block (30 min)
Go Tour: Methods and Interfaces — https://tour.golang.org/methods/1
Complete all 26 pages. Pay attention to: nil interface values, empty interface, type assertions.
