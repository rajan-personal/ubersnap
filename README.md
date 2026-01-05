# Flash Sale Coupon System

A high-performance REST API for a flash sale coupon system built with Golang, PostgreSQL, and Docker. The system is designed to handle high concurrency while guaranteeing strict data consistency.

## Features

- ✅ High concurrency support with database-level locking
- ✅ Strict data consistency with PostgreSQL transactions
- ✅ Race condition prevention using unique constraints
- ✅ Atomic operations for claim processing
- ✅ Docker and Docker Compose support for easy deployment

## Prerequisites

- Docker Desktop (or Docker Engine + Docker Compose)
- Optional: Go 1.21+ (for local development without Docker)

## How to Run

### Using Docker Compose (Recommended)

1. Clone the repository:
```bash
git clone <repository-url>
cd ubersnap
```

2. Start the application:
```bash
docker-compose up --build
```

The API will be available at `http://localhost:8080`

3. To stop the application:
```bash
docker-compose down
```

### Using Go Locally

If you prefer to run without Docker:

1. Ensure PostgreSQL is installed and running locally
2. Create a database named `coupons`
3. Set environment variables or use defaults:
```bash
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=postgres
export DB_NAME=coupons
```

4. Run the application:
```bash
go mod download
go run main.go
```

## API Specifications

### 1. Create Coupon
Creates a new coupon in the system.

**Endpoint:** `POST /api/coupons`

**Request Body:**
```json
{
  "name": "PROMO_SUPER",
  "amount": 100
}
```

**Response:** `201 Created`

**Example:**
```bash
curl -X POST http://localhost:8080/api/coupons \
  -H "Content-Type: application/json" \
  -d '{"name":"PROMO_SUPER","amount":100}'
```

### 2. Claim Coupon
Claims a coupon for a specific user.

**Endpoint:** `POST /api/coupons/claim`

**Request Body:**
```json
{
  "user_id": "user_12345",
  "coupon_name": "PROMO_SUPER"
}
```

**Response Codes:**
- `200 OK` - Successfully claimed
- `400 Bad Request` - No stock available or invalid request
- `404 Not Found` - Coupon doesn't exist
- `409 Conflict` - User already claimed this coupon

**Example:**
```bash
curl -X POST http://localhost:8080/api/coupons/claim \
  -H "Content-Type: application/json" \
  -d '{"user_id":"user_12345","coupon_name":"PROMO_SUPER"}'
```

### 3. Get Coupon Details
Retrieves detailed information about a coupon.

**Endpoint:** `GET /api/coupons/{name}`

**Response Body:**
```json
{
  "name": "PROMO_SUPER",
  "amount": 100,
  "remaining_amount": 95,
  "claimed_by": ["user_12345", "user_67890"]
}
```

**Example:**
```bash
curl http://localhost:8080/api/coupons/PROMO_SUPER
```

## How to Test

### Manual Testing

You can use the provided curl commands above or tools like Postman to test the API.

### Concurrent Testing Script

To test the system under high concurrency, use this bash script:

```bash
#!/bin/bash

# Create a coupon with limited stock
curl -X POST http://localhost:8080/api/coupons \
  -H "Content-Type: application/json" \
  -d '{"name":"FLASH_SALE","amount":5}'

# Flash Sale Attack: 50 concurrent requests for 5 items
echo "Starting Flash Sale Attack (50 requests, 5 items)..."
for i in {1..50}; do
  curl -X POST http://localhost:8080/api/coupons/claim \
    -H "Content-Type: application/json" \
    -d "{\"user_id\":\"user_$i\",\"coupon_name\":\"FLASH_SALE\"}" &
done
wait

# Check results
curl http://localhost:8080/api/coupons/FLASH_SALE

# Double Dip Attack: Same user tries 10 times
echo "Starting Double Dip Attack (10 requests, same user)..."
curl -X POST http://localhost:8080/api/coupons \
  -H "Content-Type: application/json" \
  -d '{"name":"DOUBLE_TEST","amount":10}'

for i in {1..10}; do
  curl -X POST http://localhost:8080/api/coupons/claim \
    -H "Content-Type: application/json" \
    -d '{"user_id":"same_user","coupon_name":"DOUBLE_TEST"}' &
done
wait

# Check results - should only have 1 claim
curl http://localhost:8080/api/coupons/DOUBLE_TEST
```

Save as `test.sh`, make executable with `chmod +x test.sh`, and run with `./test.sh`.

### Go Test File

Run the automated tests:

```bash
go test ./tests/... -v
```

## Architecture Notes

### Database Design

The system uses two separate tables to ensure data integrity:

#### Coupons Table
```sql
CREATE TABLE coupons (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) UNIQUE NOT NULL,
    amount INTEGER NOT NULL,
    remaining_amount INTEGER NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

#### Claims Table
```sql
CREATE TABLE claims (
    id SERIAL PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    coupon_name VARCHAR(255) NOT NULL,
    claimed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, coupon_name)
);
```

The `UNIQUE(user_id, coupon_name)` constraint ensures a user can only claim a specific coupon once, preventing duplicate claims even under high concurrency.

### Concurrency Control Strategy

The system implements multiple layers of protection against race conditions:

1. **Database Transactions**: All claim operations are wrapped in transactions to ensure atomicity.

2. **Row-Level Locking**: Using PostgreSQL's `SELECT ... FOR UPDATE` to lock the coupon row during claim processing, preventing concurrent modifications.

3. **Unique Constraints**: The database enforces uniqueness on `(user_id, coupon_name)` pairs at the schema level.

4. **Atomic Operations**: The claim process follows this sequence within a transaction:
   - Lock the coupon row
   - Check remaining stock
   - Insert claim record (fails if duplicate)
   - Decrement stock
   - Commit transaction

This design ensures that:
- **Flash Sale Attack**: Even with 50 concurrent requests for 5 items, exactly 5 claims succeed and remaining_amount becomes 0
- **Double Dip Attack**: Even with 10 concurrent requests from the same user, only 1 claim succeeds

### Technology Choices

- **Golang**: High performance, excellent concurrency support with goroutines
- **PostgreSQL**: ACID compliance, robust transaction support, row-level locking
- **Gorilla Mux**: Lightweight, flexible HTTP router
- **Docker**: Consistent deployment across environments

## Project Structure

```
.
├── main.go                 # Application entry point and database initialization
├── internal/
│   ├── models/
│   │   └── models.go      # Data models and request/response structures
│   ├── repository/
│   │   └── repository.go  # Database operations with transaction support
│   └── handler/
│       └── handler.go     # HTTP handlers and request validation
├── tests/
│   └── integration_test.go # Integration tests
├── Dockerfile             # Container image definition
├── docker-compose.yml     # Multi-container orchestration
└── README.md             # This file
```

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| DB_HOST | localhost | PostgreSQL host |
| DB_PORT | 5432 | PostgreSQL port |
| DB_USER | postgres | Database user |
| DB_PASSWORD | postgres | Database password |
| DB_NAME | coupons | Database name |
| PORT | 8080 | Application port |

## Error Handling

The API returns appropriate HTTP status codes:

- `200 OK` - Successful claim
- `201 Created` - Coupon created
- `400 Bad Request` - Invalid input or insufficient stock
- `404 Not Found` - Coupon not found
- `409 Conflict` - Already claimed or duplicate coupon name
- `500 Internal Server Error` - Server error

## Development

To add new features or modify the code:

1. Modify the code in the `internal/` directory
2. Rebuild and restart: `docker-compose up --build`
3. Test your changes using the API endpoints

## License

This project is part of a technical assessment.
