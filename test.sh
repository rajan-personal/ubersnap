#!/bin/bash

echo "=========================================="
echo "Flash Sale Coupon System - Test Script"
echo "=========================================="
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

BASE_URL="http://localhost:8080"

# Function to check if server is running
check_server() {
    if ! curl -s "${BASE_URL}/api/coupons/test" > /dev/null 2>&1; then
        echo -e "${RED}Error: Server is not running at ${BASE_URL}${NC}"
        echo "Please start the server first with: docker-compose up"
        exit 1
    fi
}

# Test 1: Flash Sale Attack
test_flash_sale() {
    echo -e "${YELLOW}Test 1: Flash Sale Attack${NC}"
    echo "Creating coupon with 5 items..."
    
    curl -s -X POST "${BASE_URL}/api/coupons" \
        -H "Content-Type: application/json" \
        -d '{"name":"FLASH_SALE","amount":5}' > /dev/null
    
    echo "Launching 50 concurrent requests..."
    
    success_count=0
    for i in {1..50}; do
        response=$(curl -s -o /dev/null -w "%{http_code}" -X POST "${BASE_URL}/api/coupons/claim" \
            -H "Content-Type: application/json" \
            -d "{\"user_id\":\"user_$i\",\"coupon_name\":\"FLASH_SALE\"}") &
        
        if [ $i -eq 25 ]; then
            echo "  Progress: 50%..."
        fi
    done
    
    wait
    echo "  Progress: 100%"
    
    echo ""
    echo "Results:"
    curl -s "${BASE_URL}/api/coupons/FLASH_SALE" | python3 -m json.tool
    echo ""
}

# Test 2: Double Dip Attack
test_double_dip() {
    echo -e "${YELLOW}Test 2: Double Dip Attack${NC}"
    echo "Creating coupon with 10 items..."
    
    curl -s -X POST "${BASE_URL}/api/coupons" \
        -H "Content-Type: application/json" \
        -d '{"name":"DOUBLE_DIP","amount":10}' > /dev/null
    
    echo "Launching 10 concurrent requests from the same user..."
    
    for i in {1..10}; do
        curl -s -o /dev/null -X POST "${BASE_URL}/api/coupons/claim" \
            -H "Content-Type: application/json" \
            -d '{"user_id":"same_user","coupon_name":"DOUBLE_DIP"}' &
    done
    
    wait
    
    echo ""
    echo "Results:"
    curl -s "${BASE_URL}/api/coupons/DOUBLE_DIP" | python3 -m json.tool
    echo ""
}

# Test 3: Basic CRUD Operations
test_basic_crud() {
    echo -e "${YELLOW}Test 3: Basic CRUD Operations${NC}"
    
    echo "1. Creating a coupon..."
    response=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST "${BASE_URL}/api/coupons" \
        -H "Content-Type: application/json" \
        -d '{"name":"BASIC_TEST","amount":100}')
    
    http_code=$(echo "$response" | grep "HTTP_CODE" | cut -d: -f2)
    if [ "$http_code" = "201" ]; then
        echo -e "  ${GREEN}✓ Coupon created successfully${NC}"
    else
        echo -e "  ${RED}✗ Failed to create coupon (HTTP $http_code)${NC}"
    fi
    
    echo ""
    echo "2. Claiming a coupon..."
    response=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST "${BASE_URL}/api/coupons/claim" \
        -H "Content-Type: application/json" \
        -d '{"user_id":"test_user_1","coupon_name":"BASIC_TEST"}')
    
    http_code=$(echo "$response" | grep "HTTP_CODE" | cut -d: -f2)
    if [ "$http_code" = "200" ]; then
        echo -e "  ${GREEN}✓ Coupon claimed successfully${NC}"
    else
        echo -e "  ${RED}✗ Failed to claim coupon (HTTP $http_code)${NC}"
    fi
    
    echo ""
    echo "3. Getting coupon details..."
    curl -s "${BASE_URL}/api/coupons/BASIC_TEST" | python3 -m json.tool
    
    echo ""
    echo "4. Attempting duplicate claim (should fail)..."
    response=$(curl -s -w "\nHTTP_CODE:%{http_code}" -X POST "${BASE_URL}/api/coupons/claim" \
        -H "Content-Type: application/json" \
        -d '{"user_id":"test_user_1","coupon_name":"BASIC_TEST"}')
    
    http_code=$(echo "$response" | grep "HTTP_CODE" | cut -d: -f2)
    if [ "$http_code" = "409" ]; then
        echo -e "  ${GREEN}✓ Duplicate claim correctly rejected (HTTP 409)${NC}"
    else
        echo -e "  ${RED}✗ Expected HTTP 409, got HTTP $http_code${NC}"
    fi
    
    echo ""
}

# Main execution
main() {
    check_server
    
    echo ""
    test_basic_crud
    echo "=========================================="
    echo ""
    test_flash_sale
    echo "=========================================="
    echo ""
    test_double_dip
    echo "=========================================="
    echo ""
    echo -e "${GREEN}All tests completed!${NC}"
    echo ""
}

main
