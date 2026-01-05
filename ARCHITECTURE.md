# System Architecture Diagram

## Request Flow

```
┌─────────────┐
│   Client    │
│  (curl/app) │
└──────┬──────┘
       │ HTTP Request
       ▼
┌─────────────────────────────────────────────────────┐
│              Docker Container: App                  │
│                                                     │
│  ┌──────────────────────────────────────────────┐  │
│  │         main.go (Entry Point)                │  │
│  │  - Initialize DB connection                  │  │
│  │  - Setup routes                              │  │
│  │  - Start HTTP server :8080                   │  │
│  └────────────┬─────────────────────────────────┘  │
│               │                                     │
│               ▼                                     │
│  ┌──────────────────────────────────────────────┐  │
│  │      internal/handler/handler.go             │  │
│  │  - HTTP request validation                   │  │
│  │  - JSON parsing                              │  │
│  │  - Response formatting                       │  │
│  │  - Error handling                            │  │
│  └────────────┬─────────────────────────────────┘  │
│               │                                     │
│               ▼                                     │
│  ┌──────────────────────────────────────────────┐  │
│  │   internal/repository/repository.go          │  │
│  │  - Database transactions                     │  │
│  │  - Row-level locking (FOR UPDATE)            │  │
│  │  - Atomic operations                         │  │
│  │  - SQL query execution                       │  │
│  └────────────┬─────────────────────────────────┘  │
│               │ SQL Queries                         │
└───────────────┼─────────────────────────────────────┘
                │
                ▼
┌─────────────────────────────────────────────────────┐
│         Docker Container: PostgreSQL                │
│                                                     │
│  ┌──────────────────────────────────────────────┐  │
│  │         Database: coupons                    │  │
│  │                                              │  │
│  │  ┌────────────────────────────────────────┐ │  │
│  │  │  Table: coupons                        │ │  │
│  │  │  - id (PRIMARY KEY)                    │ │  │
│  │  │  - name (UNIQUE)                       │ │  │
│  │  │  - amount                              │ │  │
│  │  │  - remaining_amount                    │ │  │
│  │  │  - created_at                          │ │  │
│  │  └────────────────────────────────────────┘ │  │
│  │                                              │  │
│  │  ┌────────────────────────────────────────┐ │  │
│  │  │  Table: claims                         │ │  │
│  │  │  - id (PRIMARY KEY)                    │ │  │
│  │  │  - user_id                             │ │  │
│  │  │  - coupon_name                         │ │  │
│  │  │  - claimed_at                          │ │  │
│  │  │  - UNIQUE(user_id, coupon_name) ←──── │ │  │
│  │  │    Prevents duplicate claims           │ │  │
│  │  └────────────────────────────────────────┘ │  │
│  └──────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────┘
```

## Concurrency Control Flow

### Scenario: Multiple Users Try to Claim Same Coupon

```
User 1                User 2                User 3
  │                     │                     │
  │ POST /claim         │ POST /claim         │ POST /claim
  └─────────────────────┴─────────────────────┘
                        │
                        ▼
              ┌─────────────────────┐
              │   Transaction 1     │ ← User 1's request
              │   BEGIN             │
              │   SELECT ... FOR    │ ← Locks coupon row
              │   UPDATE            │
              └─────────┬───────────┘
                        │
          ┌─────────────┼─────────────┐
          │             │             │
          ▼             ▼             ▼
    ┌─────────┐   ┌─────────┐   ┌─────────┐
    │ Trans 2 │   │ Trans 3 │   │ Trans 4 │
    │ WAITING │   │ WAITING │   │ WAITING │ ← Other requests wait
    └─────────┘   └─────────┘   └─────────┘
    
Transaction 1 continues:
  1. Check: remaining_amount > 0? ✓ Yes
  2. Insert claim (user_id, coupon_name) ✓ Success
  3. Update: remaining_amount -= 1
  4. COMMIT ← Releases lock
  
Now Transaction 2 can proceed:
  1. SELECT ... FOR UPDATE ← Gets lock
  2. Check: remaining_amount > 0? ✓ Yes
  3. Insert claim (user_id, coupon_name) ✓ Success
  4. Update: remaining_amount -= 1
  5. COMMIT
  
... and so on until stock reaches 0
```

### Scenario: Same User Tries to Claim Twice

```
Same User
  │
  ├─ Request 1: POST /claim (thread 1)
  │
  └─ Request 2: POST /claim (thread 2)
        │
        ▼
  ┌─────────────────────────────────┐
  │      Transaction 1 (Thread 1)   │
  │      BEGIN                       │
  │      SELECT ... FOR UPDATE       │ ← Gets lock first
  │      Check stock: OK             │
  │      INSERT claim ✓ Success      │
  │      UPDATE remaining_amount     │
  │      COMMIT                       │
  └─────────────────────────────────┘
        │
        ▼
  ┌─────────────────────────────────┐
  │      Transaction 2 (Thread 2)   │
  │      BEGIN                       │
  │      SELECT ... FOR UPDATE       │ ← Gets lock after T1
  │      Check stock: OK             │
  │      INSERT claim                │
  │      ✗ UNIQUE constraint error!  │ ← Database rejects duplicate
  │      ROLLBACK                     │
  └─────────────────────────────────┘
        │
        ▼
  Return 409 Conflict to user
```

## Data Model Relationships

```
┌─────────────────────┐
│      Coupons        │
│                     │
│  name: "PROMO_X"    │────┐
│  amount: 100        │    │
│  remaining: 95      │    │ Referenced by
└─────────────────────┘    │ coupon_name
                           │
                           │
                           ▼
              ┌─────────────────────┐
              │       Claims        │
              │                     │
              │  user_1, PROMO_X    │
              │  user_2, PROMO_X    │
              │  user_3, PROMO_X    │
              │  user_4, PROMO_X    │
              │  user_5, PROMO_X    │
              └─────────────────────┘
              UNIQUE(user_id, coupon_name)
              ensures no user appears twice
              for same coupon
```

## API Flow Examples

### Example 1: Successful Claim

```
Client → POST /api/coupons/claim
         {
           "user_id": "user_123",
           "coupon_name": "FLASH_SALE"
         }
           ↓
Handler → Validate input ✓
           ↓
Repository → Begin Transaction
           → Lock coupon row
           → Check stock: remaining = 5 ✓
           → Insert claim ✓
           → Update: remaining = 4
           → Commit ✓
           ↓
Handler → Return 200 OK
           ↓
Client ← Success
```

### Example 2: Already Claimed (409)

```
Client → POST /api/coupons/claim
         (same user, same coupon)
           ↓
Handler → Validate input ✓
           ↓
Repository → Begin Transaction
           → Lock coupon row
           → Check stock: OK
           → Insert claim
           → ✗ UNIQUE constraint violation
           → Rollback
           → Return ErrAlreadyClaimed
           ↓
Handler → Return 409 Conflict
           ↓
Client ← "Coupon already claimed by this user"
```

### Example 3: No Stock (400)

```
Client → POST /api/coupons/claim
           ↓
Handler → Validate input ✓
           ↓
Repository → Begin Transaction
           → Lock coupon row
           → Check stock: remaining = 0 ✗
           → Rollback
           → Return ErrInsufficientStock
           ↓
Handler → Return 400 Bad Request
           ↓
Client ← "Insufficient stock"
```

## Deployment Architecture

```
┌─────────────────────────────────────────────────────┐
│              Docker Compose Network                 │
│                                                     │
│  ┌─────────────────┐       ┌──────────────────┐   │
│  │   App Service   │       │   DB Service     │   │
│  │   Port: 8080    │◄─────►│   Port: 5432     │   │
│  │                 │  SQL  │                  │   │
│  │   Go Binary     │       │  PostgreSQL 15   │   │
│  │   Alpine Linux  │       │  Alpine Linux    │   │
│  └─────────────────┘       └──────────────────┘   │
│          ▲                          │              │
│          │ Depends On              │              │
│          │ (healthcheck)           ▼              │
│          │                  ┌─────────────┐       │
│          │                  │   Volume    │       │
│          │                  │ postgres_   │       │
│          │                  │    data     │       │
│          │                  └─────────────┘       │
└──────────┼──────────────────────────────────────────┘
           │
           │ Exposed Port 8080
           ▼
      Host Machine
   (localhost:8080)
           ▲
           │
      ┌────┴─────┐
      │  Client  │
      │   Curl   │
      │  Postman │
      └──────────┘
```

## Technology Stack

```
┌─────────────────────────────────────────┐
│           Application Layer             │
│                                         │
│  ┌───────────────────────────────────┐  │
│  │  Golang 1.21                      │  │
│  │  - Gorilla Mux (HTTP routing)     │  │
│  │  - lib/pq (PostgreSQL driver)     │  │
│  │  - Standard library               │  │
│  └───────────────────────────────────┘  │
└─────────────────────────────────────────┘
┌─────────────────────────────────────────┐
│            Database Layer               │
│                                         │
│  ┌───────────────────────────────────┐  │
│  │  PostgreSQL 15                    │  │
│  │  - ACID Transactions              │  │
│  │  - Row-level Locking              │  │
│  │  - UNIQUE Constraints             │  │
│  │  - Indexes for Performance        │  │
│  └───────────────────────────────────┘  │
└─────────────────────────────────────────┘
┌─────────────────────────────────────────┐
│         Infrastructure Layer            │
│                                         │
│  ┌───────────────────────────────────┐  │
│  │  Docker / Docker Compose          │  │
│  │  - Multi-stage builds             │  │
│  │  - Health checks                  │  │
│  │  - Volume persistence             │  │
│  │  - Network isolation              │  │
│  └───────────────────────────────────┘  │
└─────────────────────────────────────────┘
```

## Key Design Decisions

```
Problem: Race Conditions in High Concurrency
           ↓
Solution: Multi-layer Protection
           ↓
     ┌────┴────┐
     │         │
Layer 1    Layer 2    Layer 3
Database   Row-Level  Unique
Transactions Locking  Constraints
     │         │         │
     └────┬────┴────┬────┘
          │         │
          ▼         ▼
    Atomic    No Duplicates
   Operations  Possible
          │         │
          └────┬────┘
               ▼
        Guaranteed
        Consistency
```
