# Quick Start Guide

## Prerequisites
- Docker Desktop installed and running

## Steps to Run

### 1. Start the Application
```bash
cd /Users/rajan/Documents/GitHub/ubersnap
docker-compose up --build
```

Wait for the message: "Server starting on port 8080"

### 2. Test the API (New Terminal)

#### Create a Coupon
```bash
curl -X POST http://localhost:8080/api/coupons \
  -H "Content-Type: application/json" \
  -d '{"name":"PROMO_SUPER","amount":100}'
```

Expected: `201 Created`

#### Claim a Coupon
```bash
curl -X POST http://localhost:8080/api/coupons/claim \
  -H "Content-Type: application/json" \
  -d '{"user_id":"user_12345","coupon_name":"PROMO_SUPER"}'
```

Expected: `200 OK`

#### Get Coupon Details
```bash
curl http://localhost:8080/api/coupons/PROMO_SUPER | python3 -m json.tool
```

Expected:
```json
{
  "name": "PROMO_SUPER",
  "amount": 100,
  "remaining_amount": 99,
  "claimed_by": ["user_12345"]
}
```

### 3. Run Concurrency Tests
```bash
./test.sh
```

This will run:
- Flash Sale Attack (50 concurrent requests for 5 items)
- Double Dip Attack (10 requests from same user)
- Basic CRUD operations

### 4. Run Go Tests
```bash
# Make sure the server is running first
go test ./tests/... -v
```

### 5. Stop the Application
```bash
docker-compose down
```

## Troubleshooting

### Port 8080 Already in Use
```bash
# Change the port in docker-compose.yml
ports:
  - "9090:8080"  # Change left side to any available port
```

### Database Connection Issues
```bash
# Check if database is healthy
docker-compose ps

# View logs
docker-compose logs db
docker-compose logs app
```

### Reset Everything
```bash
docker-compose down -v  # Removes volumes too
docker-compose up --build
```

## API Examples

### Scenario: Flash Sale with 5 Items

```bash
# Create coupon
curl -X POST http://localhost:8080/api/coupons \
  -H "Content-Type: application/json" \
  -d '{"name":"FLASH_SALE","amount":5}'

# Multiple users try to claim
for i in {1..50}; do
  curl -X POST http://localhost:8080/api/coupons/claim \
    -H "Content-Type: application/json" \
    -d "{\"user_id\":\"user_$i\",\"coupon_name\":\"FLASH_SALE\"}" &
done
wait

# Check results - should have exactly 5 claims
curl http://localhost:8080/api/coupons/FLASH_SALE | python3 -m json.tool
```

### Scenario: User Tries to Claim Twice

```bash
# First claim - succeeds
curl -X POST http://localhost:8080/api/coupons/claim \
  -H "Content-Type: application/json" \
  -d '{"user_id":"user_999","coupon_name":"FLASH_SALE"}'

# Second claim - fails with 409
curl -X POST http://localhost:8080/api/coupons/claim \
  -H "Content-Type: application/json" \
  -d '{"user_id":"user_999","coupon_name":"FLASH_SALE"}'
```

## Key Files

- `main.go` - Application entry point
- `internal/repository/repository.go` - Database logic with transactions
- `internal/handler/handler.go` - HTTP request handlers
- `docker-compose.yml` - Container orchestration
- `test.sh` - Automated testing script

## Environment Variables

Set these in docker-compose.yml or .env file:

```env
DB_HOST=db
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=coupons
PORT=8080
```
