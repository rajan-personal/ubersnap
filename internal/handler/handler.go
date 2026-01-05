package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/RofieSagara/ubersnap/internal/models"
	"github.com/RofieSagara/ubersnap/internal/repository"
	"github.com/gorilla/mux"
)

// Handler handles HTTP requests
type Handler struct {
	repo repository.Repository
}

// NewHandler creates a new handler
func NewHandler(repo repository.Repository) *Handler {
	return &Handler{repo: repo}
}

// CreateCoupon handles POST /api/coupons
func (h *Handler) CreateCoupon(w http.ResponseWriter, r *http.Request) {
	var req models.CreateCouponRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate input
	if req.Name == "" {
		respondWithError(w, http.StatusBadRequest, "Coupon name is required")
		return
	}
	if req.Amount <= 0 {
		respondWithError(w, http.StatusBadRequest, "Amount must be positive")
		return
	}

	err := h.repo.CreateCoupon(&req)
	if err != nil {
		if errors.Is(err, repository.ErrCouponAlreadyExist) {
			respondWithError(w, http.StatusConflict, "Coupon already exists")
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to create coupon")
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// ClaimCoupon handles POST /api/coupons/claim
func (h *Handler) ClaimCoupon(w http.ResponseWriter, r *http.Request) {
	var req models.ClaimCouponRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// Validate input
	if req.UserID == "" {
		respondWithError(w, http.StatusBadRequest, "User ID is required")
		return
	}
	if req.CouponName == "" {
		respondWithError(w, http.StatusBadRequest, "Coupon name is required")
		return
	}

	err := h.repo.ClaimCoupon(&req)
	if err != nil {
		if errors.Is(err, repository.ErrAlreadyClaimed) {
			respondWithError(w, http.StatusConflict, "Coupon already claimed by this user")
			return
		}
		if errors.Is(err, repository.ErrInsufficientStock) {
			respondWithError(w, http.StatusBadRequest, "Insufficient stock")
			return
		}
		if errors.Is(err, repository.ErrCouponNotFound) {
			respondWithError(w, http.StatusNotFound, "Coupon not found")
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to claim coupon")
		return
	}

	w.WriteHeader(http.StatusOK)
}

// GetCoupon handles GET /api/coupons/{name}
func (h *Handler) GetCoupon(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	name := vars["name"]

	if name == "" {
		respondWithError(w, http.StatusBadRequest, "Coupon name is required")
		return
	}

	details, err := h.repo.GetCouponDetails(name)
	if err != nil {
		if errors.Is(err, repository.ErrCouponNotFound) {
			respondWithError(w, http.StatusNotFound, "Coupon not found")
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to get coupon details")
		return
	}

	respondWithJSON(w, http.StatusOK, details)
}

// Helper functions

func respondWithError(w http.ResponseWriter, code int, message string) {
	respondWithJSON(w, code, map[string]string{"error": message})
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	response, err := json.Marshal(payload)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Internal server error"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(response)
}
