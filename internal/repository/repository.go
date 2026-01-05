package repository

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/RofieSagara/ubersnap/internal/models"
	"github.com/lib/pq"
)

var (
	ErrCouponNotFound     = errors.New("coupon not found")
	ErrAlreadyClaimed     = errors.New("coupon already claimed by user")
	ErrInsufficientStock  = errors.New("insufficient stock")
	ErrCouponAlreadyExist = errors.New("coupon already exists")
)

// Repository defines the interface for coupon operations
type Repository interface {
	CreateCoupon(coupon *models.CreateCouponRequest) error
	ClaimCoupon(claim *models.ClaimCouponRequest) error
	GetCouponDetails(name string) (*models.CouponDetails, error)
}

// PostgresRepository implements Repository using PostgreSQL
type PostgresRepository struct {
	db *sql.DB
}

// NewPostgresRepository creates a new PostgreSQL repository
func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// CreateCoupon creates a new coupon
func (r *PostgresRepository) CreateCoupon(coupon *models.CreateCouponRequest) error {
	query := `
		INSERT INTO coupons (name, amount, remaining_amount)
		VALUES ($1, $2, $3)
	`
	_, err := r.db.Exec(query, coupon.Name, coupon.Amount, coupon.Amount)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			// 23505 is the PostgreSQL error code for unique violation
			if pqErr.Code == "23505" {
				return ErrCouponAlreadyExist
			}
		}
		return fmt.Errorf("failed to create coupon: %w", err)
	}
	return nil
}

// ClaimCoupon claims a coupon for a user with full transaction support
func (r *PostgresRepository) ClaimCoupon(claim *models.ClaimCouponRequest) error {
	// Start transaction
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// 1. Lock the coupon row for update (prevents race conditions)
	var couponID int
	var remainingAmount int
	query := `
		SELECT id, remaining_amount 
		FROM coupons 
		WHERE name = $1 
		FOR UPDATE
	`
	err = tx.QueryRow(query, claim.CouponName).Scan(&couponID, &remainingAmount)
	if err != nil {
		if err == sql.ErrNoRows {
			return ErrCouponNotFound
		}
		return fmt.Errorf("failed to lock coupon: %w", err)
	}

	// 2. Check if stock is available
	if remainingAmount <= 0 {
		return ErrInsufficientStock
	}

	// 3. Try to insert the claim (will fail if already claimed due to unique constraint)
	insertQuery := `
		INSERT INTO claims (user_id, coupon_name)
		VALUES ($1, $2)
	`
	_, err = tx.Exec(insertQuery, claim.UserID, claim.CouponName)
	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			// 23505 is the PostgreSQL error code for unique violation
			if pqErr.Code == "23505" {
				return ErrAlreadyClaimed
			}
		}
		return fmt.Errorf("failed to insert claim: %w", err)
	}

	// 4. Decrement the coupon stock
	updateQuery := `
		UPDATE coupons 
		SET remaining_amount = remaining_amount - 1 
		WHERE id = $1
	`
	_, err = tx.Exec(updateQuery, couponID)
	if err != nil {
		return fmt.Errorf("failed to update coupon stock: %w", err)
	}

	// 5. Commit the transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetCouponDetails retrieves detailed information about a coupon
func (r *PostgresRepository) GetCouponDetails(name string) (*models.CouponDetails, error) {
	// Get coupon information
	var details models.CouponDetails
	query := `
		SELECT name, amount, remaining_amount
		FROM coupons
		WHERE name = $1
	`
	err := r.db.QueryRow(query, name).Scan(
		&details.Name,
		&details.Amount,
		&details.RemainingAmount,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrCouponNotFound
		}
		return nil, fmt.Errorf("failed to get coupon: %w", err)
	}

	// Get all users who claimed this coupon
	claimsQuery := `
		SELECT user_id
		FROM claims
		WHERE coupon_name = $1
		ORDER BY claimed_at
	`
	rows, err := r.db.Query(claimsQuery, name)
	if err != nil {
		return nil, fmt.Errorf("failed to get claims: %w", err)
	}
	defer rows.Close()

	details.ClaimedBy = make([]string, 0)
	for rows.Next() {
		var userID string
		if err := rows.Scan(&userID); err != nil {
			return nil, fmt.Errorf("failed to scan claim: %w", err)
		}
		details.ClaimedBy = append(details.ClaimedBy, userID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating claims: %w", err)
	}

	return &details, nil
}
