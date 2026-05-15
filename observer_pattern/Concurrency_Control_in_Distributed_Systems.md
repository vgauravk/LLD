# Concurrency Control in Distributed Systems

A comprehensive guide to understanding transactions, locking, isolation levels, and concurrency control strategies.

---

## Table of Contents
1. [Prerequisites](#prerequisites)
   - [What is a Transaction?](#1-what-is-the-usage-of-transaction)
   - [Database Locking](#2-what-is-database-locking)
   - [Isolation Levels](#3-database-isolation-levels)
2. [Concurrency Control Strategies](#concurrency-control-strategies)
   - [Pessimistic Concurrency Control](#1-pessimistic-concurrency-control)
   - [Optimistic Concurrency Control](#2-optimistic-concurrency-control)
3. [Comparison](#comparison-table)
4. [Follow-up Questions & Answers](#common-follow-up-questions--answers)

---

## Prerequisites

### 1. **What is the Usage of Transaction?**

A **transaction** is a logical unit of work that ensures data consistency through ACID properties:

#### ACID Properties

- **Atomicity**: All operations complete successfully or none do (all-or-nothing)
- **Consistency**: Database moves from one valid state to another
- **Isolation**: Concurrent transactions don't interfere with each other
- **Durability**: Committed changes persist even after system failures

#### Use Cases

```sql
-- Example: Banking Transfer
BEGIN TRANSACTION;
  UPDATE accounts SET balance = balance - 100 WHERE account_id = 'A';
  UPDATE accounts SET balance = balance + 100 WHERE account_id = 'B';
COMMIT;
```

**Real-world Applications:**
- Banking transfers (debit from A, credit to B - both must happen)
- E-commerce orders (inventory update, payment processing, order creation)
- User registration (create user, send email, create profile)
- Flight booking (reserve seat, charge payment, send confirmation)

---

### 2. **What is Database Locking?**

**DB Locking** is a mechanism to control concurrent access to data resources, preventing conflicts and ensuring data integrity.

#### Types of Locks

1. **Shared Lock (S-Lock/Read Lock)**
   - Multiple transactions can read simultaneously
   - Prevents writes while reading
   - Compatible with other shared locks
   ```sql
   SELECT * FROM products WHERE id = 1 LOCK IN SHARE MODE;
   ```

2. **Exclusive Lock (X-Lock/Write Lock)**
   - Only one transaction can write
   - Blocks both reads and writes by others
   - Not compatible with any other lock
   ```sql
   SELECT * FROM products WHERE id = 1 FOR UPDATE;
   ```

#### Lock Granularity

| Granularity | Scope | Performance | Concurrency |
|------------|-------|-------------|-------------|
| **Row-level** | Single row | Higher overhead | High concurrency |
| **Page-level** | Database page | Medium overhead | Medium concurrency |
| **Table-level** | Entire table | Low overhead | Low concurrency |

#### Lock Compatibility Matrix

|           | Shared Lock | Exclusive Lock |
|-----------|-------------|----------------|
| **Shared Lock** | ✅ Compatible | ❌ Blocked |
| **Exclusive Lock** | ❌ Blocked | ❌ Blocked |

---

### 3. **Database Isolation Levels**

Isolation levels define how transaction integrity is visible to other users and systems.

#### Isolation Levels Overview

From least to most strict:

| Isolation Level | Dirty Read | Non-Repeatable Read | Phantom Read | Performance |
|----------------|-----------|---------------------|--------------|-------------|
| **Read Uncommitted** | ✅ Possible | ✅ Possible | ✅ Possible | Highest |
| **Read Committed** | ❌ Prevented | ✅ Possible | ✅ Possible | High |
| **Repeatable Read** | ❌ Prevented | ❌ Prevented | ✅ Possible | Medium |
| **Serializable** | ❌ Prevented | ❌ Prevented | ❌ Prevented | Lowest |

#### Anomalies Explained

**1. Dirty Read**
Reading uncommitted changes from another transaction.

```sql
-- Transaction A
BEGIN;
UPDATE accounts SET balance = 1000 WHERE id = 1;
-- Not committed yet

-- Transaction B (Read Uncommitted)
SELECT balance FROM accounts WHERE id = 1; -- Reads 1000

-- Transaction A
ROLLBACK; -- Balance reverts to original value
```
*Transaction B read data that never existed!*

**2. Non-Repeatable Read**
Same query returns different results within the same transaction.

```sql
-- Transaction A
BEGIN;
SELECT balance FROM accounts WHERE id = 1; -- Returns 500

-- Transaction B
UPDATE accounts SET balance = 1000 WHERE id = 1;
COMMIT;

-- Transaction A
SELECT balance FROM accounts WHERE id = 1; -- Returns 1000
-- Different value in same transaction!
```

**3. Phantom Read**
New rows appear or disappear between reads in the same transaction.

```sql
-- Transaction A
BEGIN;
SELECT COUNT(*) FROM orders WHERE status = 'pending'; -- Returns 5

-- Transaction B
INSERT INTO orders (status) VALUES ('pending');
COMMIT;

-- Transaction A
SELECT COUNT(*) FROM orders WHERE status = 'pending'; -- Returns 6
-- Phantom row appeared!
```

#### Setting Isolation Levels

```sql
-- PostgreSQL
SET TRANSACTION ISOLATION LEVEL READ COMMITTED;

-- MySQL
SET SESSION TRANSACTION ISOLATION LEVEL REPEATABLE READ;

-- SQL Server
SET TRANSACTION ISOLATION LEVEL SERIALIZABLE;
```

---

## Concurrency Control Strategies

### **1. Pessimistic Concurrency Control**

**Philosophy**: "Assume conflicts will happen, so lock resources proactively"

#### How it Works

**Step-by-step Process:**
1. Acquire locks before accessing data
2. Hold locks during entire transaction
3. Release locks after commit/rollback

#### Example: Banking Transfer

```sql
BEGIN TRANSACTION;

-- Lock accounts before reading/updating
SELECT balance FROM accounts WHERE id = 101 FOR UPDATE;
SELECT balance FROM accounts WHERE id = 102 FOR UPDATE;

-- Perform business logic
DECLARE @balance1 INT, @balance2 INT;
SET @balance1 = (SELECT balance FROM accounts WHERE id = 101);
SET @balance2 = (SELECT balance FROM accounts WHERE id = 102);

-- Validate sufficient balance
IF @balance1 >= 100
BEGIN
    -- Perform updates
    UPDATE accounts SET balance = balance - 100 WHERE id = 101;
    UPDATE accounts SET balance = balance + 100 WHERE id = 102;
    COMMIT;
END
ELSE
BEGIN
    ROLLBACK;
END
```

#### Characteristics

| Pros | Cons |
|------|------|
| ✅ Prevents conflicts before they occur | ❌ Lower throughput due to blocking |
| ✅ Guarantees consistency | ❌ Risk of deadlocks |
| ✅ Simple to reason about | ❌ Not scalable in distributed systems |
| ✅ No retry logic needed | ❌ Reduced concurrency |

#### Best For

- High contention scenarios (many users accessing same data)
- Critical financial transactions
- When conflicts are frequent (>10% collision rate)
- Single-database systems
- Operations that must succeed first time

---

### **2. Optimistic Concurrency Control**

**Philosophy**: "Assume conflicts are rare, detect and handle them when they occur"

#### How it Works

**Step-by-step Process:**
1. Read data without locks
2. Perform business logic
3. Before commit, check if data has changed
4. If changed, abort and retry; otherwise commit

#### Techniques

**1. Version-based Approach**

```sql
-- Table schema
CREATE TABLE inventory (
    product_id INT PRIMARY KEY,
    stock INT,
    version INT DEFAULT 0
);

-- Step 1: Read with version
SELECT product_id, stock, version 
FROM inventory 
WHERE product_id = 1;
-- Returns: {product_id: 1, stock: 50, version: 5}

-- Step 2: Business logic (no locks held)
-- Calculate new stock: 50 - 10 = 40

-- Step 3: Update with version check
UPDATE inventory 
SET stock = 40, version = 6 
WHERE product_id = 1 AND version = 5;

-- Check affected rows
IF @@ROWCOUNT = 0
BEGIN
    -- Conflict detected! Another transaction updated this row.
    -- Retry the entire operation
    PRINT 'Conflict detected, retrying...';
END
```

**2. Timestamp-based Approach**

```sql
-- Table schema
CREATE TABLE products (
    id INT PRIMARY KEY,
    name VARCHAR(100),
    price DECIMAL(10,2),
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Step 1: Read with timestamp
SELECT id, name, price, updated_at 
FROM products 
WHERE id = 1;
-- Returns: {id: 1, price: 99.99, updated_at: '2024-01-15 10:30:00'}

-- Step 2: Update with timestamp check
UPDATE products 
SET price = 89.99, 
    updated_at = CURRENT_TIMESTAMP
WHERE id = 1 
  AND updated_at = '2024-01-15 10:30:00';

-- If affected_rows = 0, conflict detected!
```

**3. Snapshot Isolation (Database-level)**

```sql
-- PostgreSQL automatically uses snapshot isolation
BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ;

-- Each transaction sees a consistent snapshot
SELECT * FROM orders WHERE user_id = 123;

-- Other transactions can modify data, but this transaction
-- sees the snapshot from when it started

-- Detect write-write conflicts at commit time
UPDATE orders SET status = 'shipped' WHERE id = 456;

COMMIT; -- Will fail if another transaction modified this row
```

#### Application-Level Implementation

```python
# Python example with retry logic
def update_inventory(product_id, quantity):
    max_retries = 3
    retry_count = 0
    
    while retry_count < max_retries:
        # Read current version
        product = db.query(
            "SELECT stock, version FROM inventory WHERE product_id = ?",
            [product_id]
        )
        
        old_version = product['version']
        new_stock = product['stock'] - quantity
        
        if new_stock < 0:
            raise InsufficientStock()
        
        # Try to update with version check
        result = db.execute(
            """UPDATE inventory 
               SET stock = ?, version = ? 
               WHERE product_id = ? AND version = ?""",
            [new_stock, old_version + 1, product_id, old_version]
        )
        
        if result.affected_rows > 0:
            return True  # Success!
        
        # Conflict detected, retry
        retry_count += 1
        time.sleep(0.1 * retry_count)  # Exponential backoff
    
    raise ConcurrencyException("Failed after max retries")
```

#### Characteristics

| Pros | Cons |
|------|------|
| ✅ Higher throughput (no blocking) | ❌ Transactions may need to retry |
| ✅ Scales better in distributed systems | ❌ Wasted work if conflicts are frequent |
| ✅ No deadlocks | ❌ More complex application code |
| ✅ Better for read-heavy workloads | ❌ Retry logic adds latency |

#### Best For

- Read-heavy workloads (95%+ reads)
- Low contention scenarios (<5% collision rate)
- Distributed/microservices architectures
- Long-running transactions
- Web applications with many concurrent users

---

## Comparison Table

| Aspect | Pessimistic | Optimistic |
|--------|------------|------------|
| **Lock Strategy** | Lock early (before read) | No locks (check at commit) |
| **Conflict Detection** | Before execution | At commit time |
| **Performance** | Lower (blocking) | Higher (non-blocking) |
| **Scalability** | Poor in distributed | Better in distributed |
| **Retry Logic** | Not needed | Required on conflict |
| **Deadlock Risk** | High | None |
| **Best For** | High contention | Low contention |
| **Implementation** | Database-level | Application-level |
| **Network Calls** | Fewer (lock once) | More (retry on conflict) |

---

## Common Follow-up Questions & Answers

### **Q1: What is a Deadlock and how do you prevent it?**

#### **Answer:**

A **deadlock** occurs when two or more transactions wait indefinitely for each other to release locks, creating a circular dependency.

#### Classic Deadlock Example

```sql
-- Transaction A
BEGIN;
UPDATE accounts SET balance = balance - 100 WHERE id = 1; -- Locks Row 1
-- Waiting for Row 2...
UPDATE accounts SET balance = balance + 100 WHERE id = 2; -- Blocked!

-- Transaction B (running simultaneously)
BEGIN;
UPDATE accounts SET balance = balance - 50 WHERE id = 2;  -- Locks Row 2
-- Waiting for Row 1...
UPDATE accounts SET balance = balance + 50 WHERE id = 1;  -- Blocked!

-- Both transactions wait forever!
```

#### Prevention Strategies

**1. Lock Ordering**
Always acquire locks in the same order across all transactions.

```sql
-- Good: Always lock lower ID first
BEGIN;
UPDATE accounts SET balance = balance - 100 WHERE id = 1; -- Lock 1
UPDATE accounts SET balance = balance + 100 WHERE id = 2; -- Lock 2
COMMIT;

-- Both transactions follow same order → No deadlock
```

**2. Lock Timeout**
Set a timeout and retry if lock acquisition fails.

```sql
-- PostgreSQL
SET lock_timeout = '5s';

-- MySQL
SET innodb_lock_wait_timeout = 5;
```

**3. Deadlock Detection & Resolution**
Database automatically detects cycles and aborts one transaction.

```python
try:
    execute_transaction()
except DeadlockException:
    # Retry with exponential backoff
    retry_transaction()
```

**4. Use Optimistic Locking**
Avoid locks altogether—no locks, no deadlocks!

---

### **Q2: How does Two-Phase Locking (2PL) work?**

#### **Answer:**

**Two-Phase Locking (2PL)** is a pessimistic concurrency control protocol that ensures serializability by dividing lock management into two phases.

#### The Two Phases

**Phase 1: Growing Phase**
- Transaction can acquire locks
- Cannot release any locks
- Accumulate all needed locks

**Phase 2: Shrinking Phase**
- Transaction can release locks
- Cannot acquire new locks
- Release all locks

```
Locks Held
    ^
    |     Growing Phase    Shrinking Phase
    |        /\                 \
    |       /  \                 \
    |      /    \                 \
    |     /      \                 \
    |    /        \                 \
    +---|----------|----------------|---> Time
      Start    Lock Point        End
```

#### Example

```sql
BEGIN TRANSACTION;

-- Growing Phase: Acquire locks
LOCK TABLE accounts IN SHARE MODE;           -- Lock 1
SELECT * FROM accounts WHERE id = 1;         
LOCK ROW accounts WHERE id = 1 EXCLUSIVE;    -- Lock 2
UPDATE accounts SET balance = 1000 WHERE id = 1;

-- Lock Point: No more locks acquired from here

-- Shrinking Phase: Release locks
UNLOCK accounts WHERE id = 1;                -- Release Lock 2
COMMIT;                                      -- Release Lock 1
```

#### Variants

**1. Basic 2PL**
- Follows strict growing/shrinking phases
- ⚠️ Still allows cascading rollbacks

**2. Strict 2PL (S2PL)**
- Hold **all** locks until commit/abort
- Prevents cascading rollbacks
- Most commonly used in practice

**3. Rigorous 2PL**
- Hold **exclusive** locks until end
- Allows releasing shared locks early
- Slightly better concurrency

#### Guarantees

✅ **Serializability**: Equivalent to some serial execution  
❌ **Deadlock-free**: Can still deadlock (need prevention)

---

### **Q3: What is MVCC (Multi-Version Concurrency Control)?**

#### **Answer:**

**MVCC** is an optimistic approach that maintains multiple versions of data, allowing readers and writers to work without blocking each other.

#### How MVCC Works

```
Time    →
        T1          T2          T3
Row:  [v1:100] → [v2:200] → [v3:150]
      (T1=10)   (T2=20)    (T3=30)

Transaction A (started at T=15):
  - Sees v1 (100)  ← Consistent snapshot

Transaction B (started at T=25):
  - Sees v2 (200)  ← Different snapshot

Transaction C (started at T=35):
  - Sees v3 (150)  ← Latest version
```

#### Implementation Example (PostgreSQL-style)

```sql
-- Table structure (hidden columns)
CREATE TABLE accounts (
    id INT,
    balance INT,
    -- Hidden MVCC columns:
    xmin INT,      -- Transaction ID that created this version
    xmax INT       -- Transaction ID that deleted/updated this version
);

-- Transaction 1 (TID=100)
BEGIN;
INSERT INTO accounts VALUES (1, 500);  -- Creates version (xmin=100, xmax=NULL)
COMMIT;

-- Transaction 2 (TID=101) - started before T1 commits
BEGIN;
SELECT * FROM accounts WHERE id = 1;  -- Sees nothing (100 not visible yet)

-- Transaction 3 (TID=102)
BEGIN;
UPDATE accounts SET balance = 600 WHERE id = 1;
-- Old version: (xmin=100, xmax=102)
-- New version: (xmin=102, xmax=NULL)
COMMIT;

-- Transaction 4 (TID=103) - started before T3 commits
SELECT * FROM accounts WHERE id = 1;  -- Sees balance=500 (old version)

-- Transaction 5 (TID=104) - started after T3 commits
SELECT * FROM accounts WHERE id = 1;  -- Sees balance=600 (new version)
```

#### Benefits

| Feature | Benefit |
|---------|---------|
| **Readers don't block writers** | High concurrency |
| **Writers don't block readers** | No read locks needed |
| **Consistent snapshots** | Point-in-time queries |
| **No lock contention** | Better performance |

#### Garbage Collection

Old versions must be cleaned up to prevent bloat.

```sql
-- PostgreSQL VACUUM
VACUUM accounts;  -- Removes dead row versions

-- Manual cleanup in application
DELETE FROM accounts_history 
WHERE version_timestamp < NOW() - INTERVAL '30 days';
```

#### Databases Using MVCC

- ✅ PostgreSQL (default)
- ✅ Oracle Database
- ✅ MySQL InnoDB (with consistent read)
- ✅ SQL Server (with snapshot isolation)
- ✅ CockroachDB

---

### **Q4: How do distributed transactions work (2PC)?**

#### **Answer:**

Distributed transactions coordinate commits across multiple databases/services using protocols like **Two-Phase Commit (2PC)**.

#### Two-Phase Commit Protocol

**Phase 1: Prepare (Voting)**
```
Coordinator                  Participant A         Participant B
    |                              |                     |
    |------ PREPARE ------------->|                     |
    |------ PREPARE ------------------------------>|
    |                              |                     |
    |<------ VOTE YES -------------|                     |
    |<------ VOTE YES --------------------------|
    |                              |                     |
```

**Phase 2: Commit**
```
Coordinator                  Participant A         Participant B
    |                              |                     |
    |------ COMMIT --------------->|                     |
    |------ COMMIT ------------------------------->|
    |                              |                     |
    |<------ ACK ------------------|                     |
    |<------ ACK ------------------------------|
    |                              |                     |
```

#### Example Implementation

```sql
-- Coordinator
BEGIN DISTRIBUTED TRANSACTION;

-- Phase 1: Prepare
PREPARE TRANSACTION ON db1 AS 'txn_123';
PREPARE TRANSACTION ON db2 AS 'txn_123';

-- Both returned YES

-- Phase 2: Commit
COMMIT PREPARED 'txn_123' ON db1;
COMMIT PREPARED 'txn_123' ON db2;
```

```python
# Python pseudo-code
class TwoPhaseCommitCoordinator:
    def execute_distributed_transaction(self, operations):
        transaction_id = generate_id()
        
        # Phase 1: Prepare
        votes = []
        for participant in self.participants:
            vote = participant.prepare(transaction_id, operations)
            votes.append(vote)
        
        # Decision
        if all(vote == 'YES' for vote in votes):
            # Phase 2: Commit
            for participant in self.participants:
                participant.commit(transaction_id)
            return 'COMMITTED'
        else:
            # Phase 2: Abort
            for participant in self.participants:
                participant.abort(transaction_id)
            return 'ABORTED'
```

#### Problems with 2PC

| Problem | Description |
|---------|-------------|
| **Blocking** | Participants wait for coordinator decision |
| **Single Point of Failure** | Coordinator crash = all blocked |
| **Performance** | 2 network round-trips minimum |
| **Partial Failures** | Hard to handle coordinator crashes |

#### Alternatives

**1. Three-Phase Commit (3PC)**
- Adds "Pre-Commit" phase
- Non-blocking but more complex

**2. Saga Pattern**
- Chain of local transactions
- Compensating transactions for rollback

```python
# Saga Pattern Example
class OrderSaga:
    def execute(self, order):
        try:
            # Step 1: Reserve inventory
            inventory_id = inventory_service.reserve(order.items)
            
            # Step 2: Process payment
            payment_id = payment_service.charge(order.total)
            
            # Step 3: Create order
            order_id = order_service.create(order)
            
            return order_id
        except Exception as e:
            # Compensating transactions (rollback)
            if payment_id:
                payment_service.refund(payment_id)
            if inventory_id:
                inventory_service.release(inventory_id)
            raise
```

**3. Event Sourcing + CQRS**
- Store events instead of state
- Eventual consistency

---

### **Q5: Lost Update Problem - How to solve it?**

#### **Answer:**

The **Lost Update Problem** occurs when two transactions read the same value and both update based on the old value, causing one update to be lost.

#### The Problem

```sql
-- Initial: balance = 100

-- Transaction A                    -- Transaction B
BEGIN;                               BEGIN;
SELECT balance FROM accounts         SELECT balance FROM accounts
WHERE id = 1;                        WHERE id = 1;
-- Reads: 100                        -- Reads: 100

-- Add 50                            -- Add 30
UPDATE accounts                      UPDATE accounts
SET balance = 150                    SET balance = 130
WHERE id = 1;                        WHERE id = 1;

COMMIT;                              COMMIT;

-- Final balance: 130 (Transaction A's update lost!)
-- Expected: 180
```

#### Solution 1: Pessimistic Locking

```sql
BEGIN;
-- Lock the row immediately
SELECT balance FROM accounts WHERE id = 1 FOR UPDATE;
-- Now only this transaction can read/write this row

UPDATE accounts SET balance = balance + 50 WHERE id = 1;
COMMIT;
-- Lock released, other transactions can proceed
```

#### Solution 2: Optimistic Locking (Version)

```sql
-- Table with version column
CREATE TABLE accounts (
    id INT PRIMARY KEY,
    balance INT,
    version INT DEFAULT 1
);

-- Transaction A
BEGIN;
SELECT balance, version FROM accounts WHERE id = 1;
-- Reads: balance=100, version=1

UPDATE accounts 
SET balance = 150, version = 2
WHERE id = 1 AND version = 1;
-- Success! (affected_rows = 1)
COMMIT;

-- Transaction B
BEGIN;
SELECT balance, version FROM accounts WHERE id = 1;
-- Reads: balance=100, version=1 (stale data)

UPDATE accounts 
SET balance = 130, version = 2
WHERE id = 1 AND version = 1;
-- Failed! (affected_rows = 0, version already changed to 2)

-- Retry logic
SELECT balance, version FROM accounts WHERE id = 1;
-- Reads: balance=150, version=2 (fresh data)

UPDATE accounts 
SET balance = 180, version = 3
WHERE id = 1 AND version = 2;
-- Success!
COMMIT;
```

#### Solution 3: Atomic Operations

```sql
-- Use database-level atomic operations
UPDATE accounts 
SET balance = balance + 50  -- Atomic increment
WHERE id = 1;

-- Works correctly even with concurrent transactions
```

#### Solution 4: Compare-and-Swap (CAS)

```python
# Application-level CAS
def update_with_cas(account_id, amount):
    while True:
        # Read current value
        current = db.query(
            "SELECT balance FROM accounts WHERE id = ?",
            [account_id]
        )
        
        new_balance = current['balance'] + amount
        
        # Try to update only if value hasn't changed
        result = db.execute(
            """UPDATE accounts 
               SET balance = ? 
               WHERE id = ? AND balance = ?""",
            [new_balance, account_id, current['balance']]
        )
        
        if result.affected_rows > 0:
            return True  # Success!
        # Else retry (value changed by another transaction)
```

---

### **Q6: What is the difference between Snapshot Isolation and Serializable?**

#### **Answer:**

Both provide high isolation, but **Serializable** is stricter and prevents all anomalies.

#### Snapshot Isolation

**How it works:**
- Each transaction sees a consistent snapshot from its start time
- Prevents dirty reads, non-repeatable reads
- Detects **write-write conflicts** (two transactions updating same row)
- ⚠️ **Doesn't prevent write-skew anomaly**

```sql
-- PostgreSQL Repeatable Read uses Snapshot Isolation
SET TRANSACTION ISOLATION LEVEL REPEATABLE READ;
```

#### Serializable

**How it works:**
- Guarantees transactions are equivalent to some serial execution
- Prevents ALL anomalies including write-skew
- Uses predicate locks or serialization graph checking

```sql
SET TRANSACTION ISOLATION LEVEL SERIALIZABLE;
```

#### Write-Skew Anomaly Example

```sql
-- Business rule: At least 1 doctor must be on-call
-- Initial: Doctor A (on-call), Doctor B (on-call)

-- Transaction A (Snapshot Isolation)
BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ;
SELECT COUNT(*) FROM doctors WHERE on_call = true;
-- Returns: 2 (both doctors on-call)

-- Check: Can I go off-call? Yes (2 > 1)
UPDATE doctors SET on_call = false WHERE id = 'A';

-- Transaction B (running simultaneously)
BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ;
SELECT COUNT(*) FROM doctors WHERE on_call = true;
-- Returns: 2 (snapshot view, doesn't see A's change)

-- Check: Can I go off-call? Yes (2 > 1)
UPDATE doctors SET on_call = false WHERE id = 'B';

COMMIT; -- Transaction A commits
COMMIT; -- Transaction B commits

-- Final state: 0 doctors on-call! ⚠️ Constraint violated!
```

**With Serializable:**
```sql
-- One transaction would be aborted due to serialization conflict
-- Database detects the dependency cycle
```

#### Comparison

| Aspect | Snapshot Isolation | Serializable |
|--------|-------------------|--------------|
| **Dirty Read** | ❌ Prevented | ❌ Prevented |
| **Non-Repeatable Read** | ❌ Prevented | ❌ Prevented |
| **Phantom Read** | ❌ Prevented | ❌ Prevented |
| **Write Skew** | ✅ Possible | ❌ Prevented |
| **Performance** | Better | Lower (more checks) |
| **Use Case** | Most applications | Financial/critical systems |

#### Detecting Write-Skew

```python
# Application-level detection
def ensure_constraint():
    with transaction(isolation='REPEATABLE READ'):
        count = db.query("SELECT COUNT(*) FROM doctors WHERE on_call = true")
        
        if count <= 1:
            raise ConstraintViolation("Need at least 1 doctor on-call")
        
        # Still vulnerable to write-skew!
        db.execute("UPDATE doctors SET on_call = false WHERE id = ?", [doctor_id])

# Solution: Use Serializable isolation
def ensure_constraint_safe():
    with transaction(isolation='SERIALIZABLE'):
        # Database will detect conflict and abort one transaction
        count = db.query("SELECT COUNT(*) FROM doctors WHERE on_call = true")
        db.execute("UPDATE doctors SET on_call = false WHERE id = ?", [doctor_id])
```

---

### **Q7: When would you use Read Uncommitted isolation?**

#### **Answer:**

**Read Uncommitted** is the lowest isolation level—it allows dirty reads but offers maximum performance.

#### Characteristics

```sql
SET TRANSACTION ISOLATION LEVEL READ UNCOMMITTED;

BEGIN;
-- Can read uncommitted changes from other transactions
SELECT * FROM orders WHERE status = 'pending';
-- Might include orders that are rolled back later!
COMMIT;
```

#### Use Cases

**1. Approximate Analytics**
```sql
-- Dashboard showing "roughly" how many orders
SET TRANSACTION ISOLATION LEVEL READ UNCOMMITTED;
SELECT COUNT(*) FROM orders WHERE created_at > '2024-01-01';
-- Fast query, exact count not critical
```

**2. Monitoring/Health Checks**
```sql
-- Check if system is responding
SET TRANSACTION ISOLATION LEVEL READ UNCOMMITTED;
SELECT 1 FROM dual;
```

**3. Reporting (Non-Critical)**
```sql
-- Generate sales report (approximate numbers acceptable)
SET TRANSACTION ISOLATION LEVEL READ UNCOMMITTED;
SELECT product_id, SUM(quantity) 
FROM order_items 
GROUP BY product_id;
```

**4. Avoiding Lock Contention**
```sql
-- Read-only query that shouldn't wait for locks
SET TRANSACTION ISOLATION LEVEL READ UNCOMMITTED WITH (NOLOCK);
SELECT * FROM large_table WHERE date < '2024-01-01';
```

#### When NOT to Use

❌ Financial calculations  
❌ Inventory management  
❌ User-facing critical data  
❌ Any data where correctness matters  
❌ Compliance/audit requirements

#### Real-World Example

```python
# Good use: Dashboard metrics
@app.route('/metrics/approximate-sales')
def get_sales_metrics():
    with db.transaction(isolation='READ UNCOMMITTED'):
        total = db.query("SELECT SUM(total) FROM orders")
        # Fast, non-blocking, approximate is fine
        return {"approximate_total": total}

# Bad use: Process refund
@app.route('/refund/<order_id>')
def process_refund(order_id):
    # ❌ NEVER use READ UNCOMMITTED here!
    with db.transaction(isolation='READ COMMITTED'):  # Minimum
        order = db.query("SELECT * FROM orders WHERE id = ?", [order_id])
        # ... process refund
```

---

### **Q8: How does optimistic locking work in distributed systems?**

#### **Answer:**

Optimistic locking in distributed systems requires additional strategies to handle network partitions, clock skew, and eventual consistency.

#### Approach 1: Version Vectors

**Version vectors** track updates from each node to detect conflicts.

```json
{
  "product_id": 123,
  "stock": 50,
  "version_vector": {
    "node1": 5,  // Node 1 has applied 5 updates
    "node2": 3,  // Node 2 has applied 3 updates
    "node3": 7   // Node 3 has applied 7 updates
  }
}
```

**Update Process:**
```python
# Node 1 updates stock
def update_stock_distributed(product_id, quantity):
    # Read current state
    product = read_from_any_node(product_id)
    
    # Increment this node's version
    product['version_vector']['node1'] += 1
    
    # Update stock
    product['stock'] -= quantity
    
    # Replicate to other nodes
    replicate_to_all_nodes(product)
```

**Conflict Detection:**
```python
def merge_versions(v1, v2):
    # Check if one version dominates the other
    if all(v1[node] >= v2[node] for node in v1.keys()):
        return v1  # v1 is newer
    elif all(v2[node] >= v1[node] for node in v2.keys()):
        return v2  # v2 is newer
    else:
        # Conflict! Need resolution strategy
        return resolve_conflict(v1, v2)
```

#### Approach 2: Conflict-free Replicated Data Types (CRDTs)

**CRDTs** are data structures designed for conflict-free merging.

**Example: Counter CRDT**
```python
class GCounter:
    """Grow-only counter (increment-only)"""
    def __init__(self, node_id):
        self.node_id = node_id
        self.counts = {}  # {node_id: count}
    
    def increment(self):
        if self.node_id not in self.counts:
            self.counts[self.node_id] = 0
        self.counts[self.node_id] += 1
    
    def value(self):
        return sum(self.counts.values())
    
    def merge(self, other):
        """Merge with another replica - always converges"""
        for node_id, count in other.counts.items():
            self.counts[node_id] = max(
                self.counts.get(node_id, 0),
                count
            )
```

**Example: Set CRDT**
```python
class ORSet:
    """Observed-Remove Set"""
    def __init__(self):
        self.elements = {}  # {element: set of unique_ids}
    
    def add(self, element):
        unique_id = generate_unique_id()
        if element not in self.elements:
            self.elements[element] = set()
        self.elements[element].add(unique_id)
    
    def remove(self, element):
        # Remove all observed unique_ids
        if element in self.elements:
            del self.elements[element]
    
    def merge(self, other):
        """Merge sets from different replicas"""
        for element, ids in other.elements.items():
            if element not in self.elements:
                self.elements[element] = set()
            self.elements[element] |= ids
```

#### Approach 3: Saga Pattern (Distributed Transactions)

**Saga** = sequence of local transactions with compensating actions.

```python
class OrderSaga:
    def __init__(self):
        self.completed_steps = []
    
    def execute(self, order):
        try:
            # Step 1: Reserve inventory
            inventory_reservation = self.reserve_inventory(order)
            self.completed_steps.append(('inventory', inventory_reservation))
            
            # Step 2: Charge payment
            payment = self.charge_payment(order)
            self.completed_steps.append(('payment', payment))
            
            # Step 3: Ship order
            shipment = self.create_shipment(order)
            self.completed_steps.append(('shipment', shipment))
            
            return {'status': 'success', 'order_id': order.id}
            
        except Exception as e:
            # Compensating transactions (undo in reverse order)
            self.rollback()
            raise
    
    def rollback(self):
        for step_type, step_data in reversed(self.completed_steps):
            if step_type == 'inventory':
                self.release_inventory(step_data)
            elif step_type == 'payment':
                self.refund_payment(step_data)
            elif step_type == 'shipment':
                self.cancel_shipment(step_data)
```

#### Approach 4: Conditional Writes (Dynamo-style)

```python
# AWS DynamoDB conditional update
def update_with_condition(table, key, expected_version, new_data):
    try:
        response = table.update_item(
            Key=key,
            UpdateExpression="SET #data = :new_data, #version = :new_version",
            ConditionExpression="#version = :expected_version",
            ExpressionAttributeNames={
                '#data': 'data',
                '#version': 'version'
            },
            ExpressionAttributeValues={
                ':new_data': new_data,
                ':expected_version': expected_version,
                ':new_version': expected_version + 1
            }
        )
        return True
    except ClientError as e:
        if e.response['Error']['Code'] == 'ConditionalCheckFailedException':
            # Version mismatch - retry
            return False
        raise
```

#### Comparison

| Approach | Consistency | Complexity | Availability |
|----------|------------|------------|--------------|
| **Version Vectors** | Eventual | Medium | High |
| **CRDTs** | Strong Eventual | Low | Very High |
| **Sagas** | Eventual | High | High |
| **Conditional Writes** | Strong | Low | Medium |

---

## Summary

### Quick Decision Tree

```
Do you have high contention (>10% conflicts)?
├─ YES → Use Pessimistic Locking
│         - Two-Phase Locking (2PL)
│         - FOR UPDATE locks
│
└─ NO → Use Optimistic Locking
          ├─ Single Database?
          │  └─ Use Version/Timestamp-based
          │
          └─ Distributed System?
             ├─ Need Strong Consistency?
             │  └─ Use Conditional Writes or 2PC
             │
             └─ Eventual Consistency OK?
                └─ Use CRDTs or Saga Pattern
```

### Best Practices

1. **Start with the right isolation level**
   - Most apps: `READ COMMITTED`
   - Financial: `SERIALIZABLE`
   - Analytics: `READ UNCOMMITTED` (carefully)

2. **Choose locking strategy based on workload**
   - Read-heavy (>90%): Optimistic
   - Write-heavy: Pessimistic
   - Mixed: Test both

3. **Always handle retries**
   - Exponential backoff
   - Maximum retry limit
   - Log conflicts for monitoring

4. **Monitor conflict rates**
   - If >10% conflicts, reconsider optimistic locking
   - Track deadlock frequency
   - Alert on anomalies

5. **Design for idempotency**
   - Retries should be safe
   - Use unique transaction IDs
   - Implement deduplication

---

## Additional Resources

- **Papers:**
  - "A Critique of ANSI SQL Isolation Levels" (Berenson et al.)
  - "Calvin: Fast Distributed Transactions" (Thomson & Abadi)
  
- **Books:**
  - "Designing Data-Intensive Applications" by Martin Kleppmann
  - "Database Internals" by Alex Petrov

- **Tools:**
  - PostgreSQL: MVCC-based, excellent documentation
  - MySQL InnoDB: Row-level locking, MVCC for reads
  - CockroachDB: Distributed serializable transactions
  - Redis: Optimistic locking with WATCH/MULTI/EXEC

---

**Document Version:** 1.0  
**Last Updated:** 2024  
**Author:** SASVA AI