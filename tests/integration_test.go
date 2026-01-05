package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"
)

const baseURL = "http://localhost:8080"

type CreateCouponRequest struct {
	Name   string `json:"name"`
	Amount int    `json:"amount"`
}

type ClaimCouponRequest struct {
	UserID     string `json:"user_id"`
	CouponName string `json:"coupon_name"`
}

type CouponDetails struct {
	Name            string   `json:"name"`
	Amount          int      `json:"amount"`
	RemainingAmount int      `json:"remaining_amount"`
	ClaimedBy       []string `json:"claimed_by"`
}

// TestFlashSaleAttack tests 50 concurrent requests for a coupon with only 5 items
func TestFlashSaleAttack(t *testing.T) {
	couponName := fmt.Sprintf("FLASH_SALE_%d", time.Now().Unix())

	// Create coupon with 5 items
	createCoupon(t, couponName, 5)

	// Launch 50 concurrent claim requests
	var wg sync.WaitGroup
	successCount := 0
	var mu sync.Mutex

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			if claimCoupon(fmt.Sprintf("user_%d", userID), couponName) {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}(i)
	}

	wg.Wait()

	// Verify results
	details := getCouponDetails(t, couponName)

	if successCount != 5 {
		t.Errorf("Expected exactly 5 successful claims, got %d", successCount)
	}

	if details.RemainingAmount != 0 {
		t.Errorf("Expected remaining_amount to be 0, got %d", details.RemainingAmount)
	}

	if len(details.ClaimedBy) != 5 {
		t.Errorf("Expected exactly 5 users in claimed_by, got %d", len(details.ClaimedBy))
	}

	t.Logf("Flash Sale Attack Test Results:")
	t.Logf("  - Concurrent Requests: 50")
	t.Logf("  - Available Stock: 5")
	t.Logf("  - Successful Claims: %d", successCount)
	t.Logf("  - Remaining Amount: %d", details.RemainingAmount)
	t.Logf("  - Users Who Claimed: %v", details.ClaimedBy)
}

// TestDoubleDipAttack tests 10 concurrent requests from the same user
func TestDoubleDipAttack(t *testing.T) {
	couponName := fmt.Sprintf("DOUBLE_DIP_%d", time.Now().Unix())

	// Create coupon with 10 items
	createCoupon(t, couponName, 10)

	// Launch 10 concurrent claim requests from the SAME user
	var wg sync.WaitGroup
	successCount := 0
	var mu sync.Mutex
	userID := "same_user_123"

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if claimCoupon(userID, couponName) {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	// Verify results
	details := getCouponDetails(t, couponName)

	if successCount != 1 {
		t.Errorf("Expected exactly 1 successful claim, got %d", successCount)
	}

	if details.RemainingAmount != 9 {
		t.Errorf("Expected remaining_amount to be 9, got %d", details.RemainingAmount)
	}

	if len(details.ClaimedBy) != 1 {
		t.Errorf("Expected exactly 1 user in claimed_by, got %d", len(details.ClaimedBy))
	}

	if len(details.ClaimedBy) > 0 && details.ClaimedBy[0] != userID {
		t.Errorf("Expected user %s in claimed_by, got %s", userID, details.ClaimedBy[0])
	}

	t.Logf("Double Dip Attack Test Results:")
	t.Logf("  - Concurrent Requests: 10")
	t.Logf("  - Same User: %s", userID)
	t.Logf("  - Available Stock: 10")
	t.Logf("  - Successful Claims: %d", successCount)
	t.Logf("  - Remaining Amount: %d", details.RemainingAmount)
	t.Logf("  - Users Who Claimed: %v", details.ClaimedBy)
}

// Helper functions

func createCoupon(t *testing.T, name string, amount int) {
	req := CreateCouponRequest{
		Name:   name,
		Amount: amount,
	}

	body, _ := json.Marshal(req)
	resp, err := http.Post(fmt.Sprintf("%s/api/coupons", baseURL), "application/json", bytes.NewBuffer(body))
	if err != nil {
		t.Fatalf("Failed to create coupon: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("Expected status 201, got %d", resp.StatusCode)
	}
}

func claimCoupon(userID, couponName string) bool {
	req := ClaimCouponRequest{
		UserID:     userID,
		CouponName: couponName,
	}

	body, _ := json.Marshal(req)
	resp, err := http.Post(fmt.Sprintf("%s/api/coupons/claim", baseURL), "application/json", bytes.NewBuffer(body))
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}

func getCouponDetails(t *testing.T, name string) *CouponDetails {
	resp, err := http.Get(fmt.Sprintf("%s/api/coupons/%s", baseURL, name))
	if err != nil {
		t.Fatalf("Failed to get coupon details: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected status 200, got %d", resp.StatusCode)
	}

	var details CouponDetails
	if err := json.NewDecoder(resp.Body).Decode(&details); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	return &details
}
