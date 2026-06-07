# Go HTTP Servers — Week 3

## Standard Library HTTP Server

```go
package main

import (
    "context"
    "encoding/json"
    "log/slog"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
)

// Handler with dependency injection (not global state)
type PaymentHandler struct {
    service PaymentService
    logger  *slog.Logger
}

func (h *PaymentHandler) Create(w http.ResponseWriter, r *http.Request) {
    var req CreatePaymentRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeError(w, http.StatusBadRequest, "invalid request body")
        return
    }
    if err := req.Validate(); err != nil {
        writeError(w, http.StatusUnprocessableEntity, err.Error())
        return
    }
    
    payment, err := h.service.Create(r.Context(), req)
    if err != nil {
        h.logger.ErrorContext(r.Context(), "create payment failed", "error", err)
        writeError(w, http.StatusInternalServerError, "internal error")
        return
    }
    
    writeJSON(w, http.StatusCreated, payment)
}

// Mux setup with chi (recommended router)
// go get github.com/go-chi/chi/v5
import "github.com/go-chi/chi/v5"
import "github.com/go-chi/chi/v5/middleware"

func newRouter(h *PaymentHandler) http.Handler {
    r := chi.NewRouter()
    
    // Global middleware (applied to all routes)
    r.Use(middleware.RequestID)      // inject X-Request-Id
    r.Use(middleware.RealIP)         // use X-Forwarded-For
    r.Use(middleware.Logger)         // request logging
    r.Use(middleware.Recoverer)      // panic recovery → 500
    r.Use(middleware.Timeout(30 * time.Second)) // request timeout
    
    // Routes
    r.Route("/api/v1", func(r chi.Router) {
        r.Use(AuthMiddleware)  // auth for all /api/v1 routes
        
        r.Post("/payments", h.Create)
        r.Get("/payments/{id}", h.Get)
        r.Delete("/payments/{id}", h.Cancel)
    })
    
    r.Get("/health/live", healthLive)
    r.Get("/health/ready", healthReady)
    
    return r
}
```

## Middleware

```go
// Auth middleware
func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        if token == "" {
            writeError(w, http.StatusUnauthorized, "missing authorization header")
            return
        }
        
        claims, err := validateJWT(strings.TrimPrefix(token, "Bearer "))
        if err != nil {
            writeError(w, http.StatusUnauthorized, "invalid token")
            return
        }
        
        // Inject claims into context
        ctx := context.WithValue(r.Context(), contextKeyUserID, claims.UserID)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// Extract from context (type-safe)
type contextKey string
const contextKeyUserID contextKey = "user_id"

func getUserID(ctx context.Context) (string, bool) {
    id, ok := ctx.Value(contextKeyUserID).(string)
    return id, ok
}

// Request ID middleware (inject unique ID for tracing)
func RequestIDMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        reqID := r.Header.Get("X-Request-Id")
        if reqID == "" {
            reqID = uuid.New().String()
        }
        ctx := context.WithValue(r.Context(), contextKeyRequestID, reqID)
        w.Header().Set("X-Request-Id", reqID)
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}
```

## Database Access (database/sql)

```go
import (
    "database/sql"
    _ "github.com/jackc/pgx/v5/stdlib"  // pgx as driver
)

type PaymentRepository struct {
    db *sql.DB
}

func NewDB(dsn string) (*sql.DB, error) {
    db, err := sql.Open("pgx", dsn)
    if err != nil { return nil, err }
    
    // Connection pool settings
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(5)
    db.SetConnMaxLifetime(30 * time.Minute)
    db.SetConnMaxIdleTime(5 * time.Minute)
    
    if err := db.Ping(); err != nil { return nil, err }
    return db, nil
}

func (r *PaymentRepository) Create(ctx context.Context, p Payment) error {
    _, err := r.db.ExecContext(ctx,
        `INSERT INTO payments (id, user_id, amount, status, idempotency_key)
         VALUES ($1, $2, $3, $4, $5)
         ON CONFLICT (idempotency_key) DO NOTHING`,
        p.ID, p.UserID, p.Amount, p.Status, p.IdempotencyKey,
    )
    return err
}

func (r *PaymentRepository) GetByID(ctx context.Context, id string) (Payment, error) {
    var p Payment
    err := r.db.QueryRowContext(ctx,
        `SELECT id, user_id, amount, status, created_at FROM payments WHERE id = $1`,
        id,
    ).Scan(&p.ID, &p.UserID, &p.Amount, &p.Status, &p.CreatedAt)
    if err == sql.ErrNoRows { return Payment{}, ErrNotFound }
    return p, err
}

// Transaction
func (r *PaymentRepository) TransferWithLedger(ctx context.Context, from, to string, amount int64) error {
    tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
    if err != nil { return err }
    defer tx.Rollback() // noop if committed
    
    // Debit from
    if _, err = tx.ExecContext(ctx, 
        `UPDATE accounts SET balance = balance - $1 WHERE id = $2 AND balance >= $1`,
        amount, from); err != nil {
        return err
    }
    
    // Credit to
    if _, err = tx.ExecContext(ctx,
        `UPDATE accounts SET balance = balance + $1 WHERE id = $2`,
        amount, to); err != nil {
        return err
    }
    
    return tx.Commit()
}
```

## Graceful Shutdown

```go
func main() {
    logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
    
    db, err := NewDB(os.Getenv("DATABASE_URL"))
    if err != nil { logger.Error("db connect failed", "error", err); os.Exit(1) }
    defer db.Close()
    
    handler := newRouter(NewPaymentHandler(db, logger))
    
    server := &http.Server{
        Addr:         ":8080",
        Handler:      handler,
        ReadTimeout:  5 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout:  120 * time.Second,
    }
    
    // Start server in goroutine
    go func() {
        logger.Info("server starting", "addr", server.Addr)
        if err := server.ListenAndServe(); err != http.ErrServerClosed {
            logger.Error("server error", "error", err)
            os.Exit(1)
        }
    }()
    
    // Wait for interrupt signal
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    
    logger.Info("shutting down server...")
    
    // Give ongoing requests up to 30 seconds to complete
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    
    if err := server.Shutdown(ctx); err != nil {
        logger.Error("server forced to shutdown", "error", err)
    }
    logger.Info("server shutdown complete")
}
```

## Testing HTTP Handlers

```go
func TestPaymentCreate(t *testing.T) {
    // Use httptest — no real server needed
    svc := &mockPaymentService{...}
    handler := NewPaymentHandler(svc, slog.Default())
    
    body := `{"amount": 1000, "currency": "INR", "idempotency_key": "test-123"}`
    req := httptest.NewRequest(http.MethodPost, "/api/v1/payments", strings.NewReader(body))
    req.Header.Set("Content-Type", "application/json")
    req.Header.Set("Authorization", "Bearer "+validTestToken)
    
    rr := httptest.NewRecorder()
    handler.Create(rr, req)
    
    assert.Equal(t, http.StatusCreated, rr.Code)
    
    var resp PaymentResponse
    json.Unmarshal(rr.Body.Bytes(), &resp)
    assert.Equal(t, "INR", resp.Currency)
}
```

## Helper Functions

```go
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
    writeJSON(w, status, map[string]string{"error": message})
}
```
