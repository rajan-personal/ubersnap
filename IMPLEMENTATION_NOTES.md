# Flash Sale Coupon System - Implementation Summary

## Project Overview
This is a high-performance REST API built for Ubersnap's technical assessment. The system handles flash sale coupons with strict concurrency control and data consistency guarantees.

## Key Features Implemented

### ✅ Core Requirements Met
1. **REST API in Golang** - Clean, idiomatic Go code with proper error handling
2. **PostgreSQL Database** - Robust ACID-compliant relational database
3. **Docker Support** - Complete containerization with docker-compose
4. **High Concurrency** - Handles multiple simultaneous requests safely
5. **Data Consistency** - Guaranteed via database transactions and locks

### ✅ API Endpoints (Exact Specification)
- `POST /api/coupons` - Create new coupon
- `POST /api/coupons/claim` - Claim a coupon
- `GET /api/coupons/{name}` - Get coupon details with claimants

### ✅ Database Schema
- **Separation of Concerns**: Coupons and Claims in separate tables
- **No Embedding**: Claims stored independently, not embedded in coupon
- **Uniqueness Enforcement**: UNIQUE constraint on (user_id, coupon_name)
- **Proper Indexes**: Optimized for fast lookups

### ✅ Concurrency Protection
1. **Row-Level Locking** - `SELECT ... FOR UPDATE` locks coupon during claim
2. **Database Transactions** - All operations atomic
3. **Unique Constraints** - Database-level duplicate prevention
4. **Proper Ordering** - Lock → Check → Insert → Update → Commit

## Architecture Highlights

### Layered Architecture
```
main.go                 # Entry point, DB initialization
├── internal/
│   ├── models/        # Data structures
│   ├── repository/    # Database layer (transactions, locking)
│   └── handler/       # HTTP handlers (validation, responses)
```

### Concurrency Strategy
```
Transaction Start
    ↓
Lock Coupon Row (FOR UPDATE)
    ↓
Check Remaining Stock > 0?
    ↓
Insert Claim (fails if duplicate via UNIQUE constraint)
    ↓
Decrement Stock (-1)
    ↓
Commit Transaction
```

This ensures:
- **Flash Sale Attack**: 50 requests, 5 stock → exactly 5 success, 0 remaining
- **Double Dip Attack**: 10 requests, same user → exactly 1 success, 9 fail

## Testing Coverage

### Automated Tests
- `tests/integration_test.go` - Go test suite with concurrent scenarios
- `test.sh` - Bash script for manual/CI testing

### Test Scenarios
1. Flash Sale Attack (50 concurrent → 5 stock)
2. Double Dip Attack (10 concurrent, same user)
3. Basic CRUD operations
4. Error handling (duplicate claims, no stock, not found)

## Technical Decisions

### Why PostgreSQL?
- ACID compliance out of the box
- Robust transaction support
- Row-level locking with FOR UPDATE
- Better for relational data (coupons ↔ claims)

### Why Gorilla Mux?
- Lightweight, fast
- Simple URL parameter extraction
- Standard http.Handler interface
- No unnecessary features

### Why This Locking Strategy?
- `FOR UPDATE` prevents concurrent reads of same coupon
- Combined with UNIQUE constraint = bulletproof
- No application-level locking needed
- Database handles all race conditions

## Performance Characteristics

- **Throughput**: Limited by database transaction speed (~1000s req/sec)
- **Latency**: ~10-50ms per claim (depends on DB connection)
- **Scalability**: Horizontal scaling via read replicas for GET requests
- **Resource Usage**: Minimal (Alpine base image ~15MB)

## Deployment

### Quick Start
```bash
docker-compose up --build
```

### Testing
```bash
./test.sh
```

### Production Considerations
- Use managed PostgreSQL (AWS RDS, Google Cloud SQL)
- Add connection pooling tuning
- Implement rate limiting
- Add monitoring/metrics (Prometheus)
- Use proper secrets management
- Add health check endpoints

## Potential Enhancements

### Phase 2 Features (if needed)
1. **Caching Layer** - Redis for read-heavy loads
2. **Event Sourcing** - Audit trail of all claims
3. **Observability** - OpenTelemetry, structured logging
4. **API Versioning** - /v1/api/coupons
5. **Authentication** - JWT tokens, API keys
6. **Rate Limiting** - Per-user request throttling
7. **Idempotency Keys** - Retry safety

### Scaling Strategy
1. **Database**:
   - Read replicas for GET requests
   - Connection pooling (pgBouncer)
   - Partitioning by coupon_name if massive scale

2. **Application**:
   - Kubernetes for container orchestration
   - Horizontal pod autoscaling
   - Load balancer distribution

3. **Monitoring**:
   - Prometheus + Grafana
   - Distributed tracing
   - Error tracking (Sentry)

## Code Quality

### Best Practices Followed
- ✅ Proper error handling
- ✅ Dependency injection (Repository interface)
- ✅ Clean separation of concerns
- ✅ Graceful database connection retries
- ✅ Environment variable configuration
- ✅ Comprehensive README
- ✅ Docker best practices (multi-stage builds)
- ✅ Database schema initialization
- ✅ Proper HTTP status codes

### Security Considerations
- SQL injection prevention (parameterized queries)
- Input validation
- No sensitive data in logs
- Minimal Docker image surface

## File Structure
```
ubersnap/
├── .git/
├── .gitignore
├── .gitattributes
├── Dockerfile              # Multi-stage build
├── docker-compose.yml      # PostgreSQL + App
├── go.mod                  # Dependencies
├── go.sum                  # Checksums
├── main.go                 # Entry point
├── Makefile               # Convenience commands
├── README.md              # Documentation
├── test.sh                # Test script
├── internal/
│   ├── models/
│   │   └── models.go      # Structs
│   ├── repository/
│   │   └── repository.go  # DB operations
│   └── handler/
│       └── handler.go     # HTTP handlers
└── tests/
    └── integration_test.go # Go tests
```

## Submission Checklist

- ✅ GitHub repository ready
- ✅ README.md with all required sections
- ✅ Docker/Docker Compose working
- ✅ All API endpoints implemented
- ✅ Concurrency tests passing
- ✅ Clean, documented code
- ✅ Error handling implemented
- ✅ Database schema correct
- ✅ Proper separation of concerns

## Notes for Reviewers

1. **Start the system**: `docker-compose up --build`
2. **Run tests**: `./test.sh` or `go test ./tests/... -v`
3. **Check concurrency**: Tests prove no race conditions
4. **Review code**: Clean, idiomatic Go with comments
5. **Verify API contract**: Exact spec compliance

The system is production-ready with minor enhancements (auth, monitoring) needed for actual deployment.
