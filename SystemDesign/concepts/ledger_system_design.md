# Design: Double-Entry Ledger System
*Core fintech concept. Every financial company uses this. Razorpay, CRED, Groww will ask.*

## What Is Double-Entry Accounting

Every financial transaction has TWO sides: a debit and a credit.
Sum of all debits = Sum of all credits (accounting equation always holds).

```
Customer pays ₹100 to Merchant via Razorpay:

Entry 1: Debit  Customer_Liability_Account  ₹100  (we owe customer less)
Entry 2: Credit Merchant_Payable_Account    ₹100  (we owe merchant more)

Razorpay takes ₹2 fee:
Entry 3: Debit  Merchant_Payable_Account    ₹2    (reduce merchant payable)
Entry 4: Credit Razorpay_Revenue_Account    ₹2    (our revenue)
```

**Key Invariant:** SUM of all entries for any transaction = 0 (debits - credits = 0).
This is enforced by the system. If violated: programming error or fraud.

## Why Not Just Balance Columns?

```sql
-- WRONG: mutable balance
UPDATE accounts SET balance = balance + 100 WHERE id = 'merchant_123';

Problems:
- Cannot audit: "what transactions made up this balance?"
- Cannot replay: "what was the balance at 2pm yesterday?"
- Race conditions: concurrent updates can corrupt balance
- No history: no way to detect fraud after the fact
```

```sql
-- RIGHT: immutable append-only journal
INSERT INTO ledger_entries (account_id, amount, type, reference_id, created_at)
VALUES ('merchant_123', 100, 'CREDIT', 'txn_abc', NOW());

Balance = SELECT SUM(CASE WHEN type='CREDIT' THEN amount ELSE -amount END) 
          FROM ledger_entries WHERE account_id = 'merchant_123';
```

## Schema Design

```sql
-- Accounts (chart of accounts)
CREATE TABLE accounts (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(255) NOT NULL,
    type        VARCHAR(50) NOT NULL,  -- ASSET, LIABILITY, EQUITY, REVENUE, EXPENSE
    currency    VARCHAR(3) NOT NULL DEFAULT 'INR',
    is_active   BOOLEAN DEFAULT TRUE,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

-- Transactions (business events — header)
CREATE TABLE transactions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    idempotency_key VARCHAR(255) UNIQUE NOT NULL,  -- prevent duplicate transactions
    description     TEXT,
    reference_type  VARCHAR(50),   -- PAYMENT, REFUND, SETTLEMENT, FEE
    reference_id    UUID,          -- foreign key to payments table, etc.
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    created_by      VARCHAR(100)   -- service that created this
);

-- Ledger Entries (the double-entry lines — immutable)
CREATE TABLE ledger_entries (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transaction_id  UUID NOT NULL REFERENCES transactions(id),
    account_id      UUID NOT NULL REFERENCES accounts(id),
    amount          NUMERIC(18, 2) NOT NULL CHECK (amount != 0),  -- always positive
    entry_type      VARCHAR(6) NOT NULL CHECK (entry_type IN ('DEBIT', 'CREDIT')),
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    
    -- No UPDATE or DELETE allowed on this table (enforced by trigger or app logic)
);

-- Index for balance calculation
CREATE INDEX idx_ledger_account_time ON ledger_entries(account_id, created_at);

-- Constraint: sum of entries per transaction must be 0
-- Enforced at application layer (DB trigger or service validation)
```

## Transaction Recording (Service Layer)

```java
@Transactional
public Transaction recordPayment(Payment payment) {
    // 1. Create transaction header
    Transaction txn = transactionRepo.insert(Transaction.builder()
        .idempotencyKey(payment.getIdempotencyKey())
        .referenceType("PAYMENT")
        .referenceId(payment.getId())
        .description("Customer payment via UPI")
        .build());
    
    // 2. Create double-entry lines
    // Debit: Customer Receivable (we received money)
    ledgerRepo.insert(LedgerEntry.builder()
        .transactionId(txn.getId())
        .accountId(CUSTOMER_RECEIVABLE_ACCOUNT)
        .amount(payment.getAmount())
        .entryType(EntryType.DEBIT)
        .build());
    
    // Credit: Merchant Payable (we owe merchant)
    ledgerRepo.insert(LedgerEntry.builder()
        .transactionId(txn.getId())
        .accountId(merchantPayableAccount(payment.getMerchantId()))
        .amount(payment.getAmount())
        .entryType(EntryType.CREDIT)
        .build());
    
    // 3. Validate: sum of entries for txn = 0
    BigDecimal sum = ledgerRepo.sumForTransaction(txn.getId());
    if (sum.compareTo(BigDecimal.ZERO) != 0) {
        throw new LedgerImbalanceException("Transaction " + txn.getId() + " does not balance: " + sum);
    }
    
    return txn;
}
```

## Balance Calculation

### Simple (Small Scale)
```sql
SELECT 
    a.name,
    SUM(CASE WHEN le.entry_type = 'CREDIT' THEN le.amount ELSE -le.amount END) as balance
FROM accounts a
JOIN ledger_entries le ON a.id = le.account_id
WHERE a.id = 'merchant_123'
GROUP BY a.id, a.name;
```

### Point-in-Time Balance
```sql
SELECT SUM(CASE WHEN entry_type = 'CREDIT' THEN amount ELSE -amount END) as balance
FROM ledger_entries
WHERE account_id = 'merchant_123'
  AND created_at <= '2025-12-31 23:59:59';
```

### Performance: Running Balance / Snapshots

For accounts with millions of entries, SUM over entire history is slow.

**Solution: Balance Snapshots**
```sql
CREATE TABLE account_balance_snapshots (
    account_id      UUID NOT NULL,
    balance         NUMERIC(18, 2) NOT NULL,
    as_of_entry_id  UUID NOT NULL,  -- last ledger entry included in this snapshot
    as_of_timestamp TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    
    PRIMARY KEY (account_id, as_of_timestamp)
);

-- Balance query with snapshot optimization:
SELECT 
    s.balance + 
    COALESCE(SUM(CASE WHEN le.entry_type = 'CREDIT' THEN le.amount ELSE -le.amount END), 0)
FROM account_balance_snapshots s
LEFT JOIN ledger_entries le ON le.account_id = s.account_id 
    AND le.created_at > s.as_of_timestamp
WHERE s.account_id = 'merchant_123'
  AND s.as_of_timestamp = (
      SELECT MAX(as_of_timestamp) FROM account_balance_snapshots 
      WHERE account_id = 'merchant_123'
  )
GROUP BY s.balance;
```

Snapshot creation: background job every night, or every N entries (e.g., every 10,000).

## Immutability Enforcement

### Approach 1: Database Triggers
```sql
CREATE OR REPLACE FUNCTION prevent_ledger_modification()
RETURNS TRIGGER AS $$
BEGIN
    RAISE EXCEPTION 'Ledger entries are immutable. Create a reversal entry instead.';
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER no_update_ledger
    BEFORE UPDATE OR DELETE ON ledger_entries
    FOR EACH ROW EXECUTE FUNCTION prevent_ledger_modification();
```

### Approach 2: Application-Level Enforcement
- `ledger_entries` table has no UPDATE/DELETE in application code
- DB user for application has only INSERT on `ledger_entries` (no UPDATE/DELETE grants)
- Schema migration only adds columns, never modifies existing

### Corrections Are Reversals
```
Wrong entry: Credited merchant ₹100 instead of ₹50 → Debit ₹100, Credit ₹50

Correction entries (new transaction, type=REVERSAL):
  Entry 1: DEBIT merchant_payable ₹100  (reverse the wrong credit)
  Entry 2: CREDIT merchant_payable ₹50  (correct amount)
  Entry 3: CREDIT adjustments_account ₹50  (the difference goes to adjustment account)

Audit trail preserved: see original error + correction.
```

## Reconciliation

Daily job to catch discrepancies between ledger and external sources.

```
Step 1: Get all payments marked SUCCESS in our payments table for yesterday.
Step 2: Get all entries in our ledger for yesterday.
Step 3: Compare: every payment should have corresponding ledger entries.
Step 4: Cross-check against bank statement (CSV from bank).
Step 5: Alert on any discrepancy > ₹1 (rounding tolerance).
```

```java
// Reconciliation service
public ReconciliationReport reconcile(LocalDate date) {
    List<Payment> payments = paymentRepo.findByDate(date);
    List<LedgerTransaction> ledgerTxns = ledgerRepo.findByDate(date);
    
    // Match payments to ledger transactions by reference_id
    Map<UUID, LedgerTransaction> ledgerByPaymentId = ledgerTxns.stream()
        .collect(Collectors.toMap(t -> t.getReferenceId(), t -> t));
    
    List<PaymentMismatch> mismatches = new ArrayList<>();
    for (Payment payment : payments) {
        LedgerTransaction txn = ledgerByPaymentId.get(payment.getId());
        if (txn == null) {
            mismatches.add(new PaymentMismatch(payment, "No ledger entry found"));
        } else if (!txn.getAmount().equals(payment.getAmount())) {
            mismatches.add(new PaymentMismatch(payment, "Amount mismatch: " + txn.getAmount() + " vs " + payment.getAmount()));
        }
    }
    
    return new ReconciliationReport(date, mismatches);
}
```

## Interview Questions on Ledger

**Q: Why not just have a balance column that you increment/decrement?**
A: Mutable balances cannot be audited (you lose history), cannot be reconciled reliably, and are prone to race conditions under concurrent transactions. Immutable append-only ledger with balance derived from sum of entries gives you full audit trail, time-travel queries, and eliminates concurrent update bugs entirely.

**Q: How do you handle the performance of balance queries at scale?**
A: Snapshots every N entries or every night. Balance = latest snapshot + sum of entries since snapshot. Snapshot creation is O(1) write, balance query is O(entries since last snapshot) instead of O(all entries).

**Q: How do you handle currency conversion in a multi-currency ledger?**
A: Each account is denominated in one currency. Cross-currency transfers use two legs with an FX conversion entry. Store both the original amount and the converted amount in the ledger entry. The exchange rate used is stored immutably for audit.
