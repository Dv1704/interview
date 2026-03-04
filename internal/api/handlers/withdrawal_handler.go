package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/victor/withdrawal-service/internal/domain"
	"github.com/victor/withdrawal-service/internal/service"
)

type WithdrawalHandler struct {
	svc *service.WithdrawalService
}

func NewWithdrawalHandler(svc *service.WithdrawalService) *WithdrawalHandler {
	return &WithdrawalHandler{svc: svc}
}

func (h *WithdrawalHandler) CreateWithdrawal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req service.CreateWithdrawalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.respondError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	withdrawal, err := h.svc.CreateWithdrawal(r.Context(), req)
	if err != nil {
		if errors.Is(err, domain.ErrValidation) {
			h.respondError(w, err.Error(), http.StatusBadRequest)
			return
		}
		if errors.Is(err, domain.ErrInsufficientBalance) {
			h.respondError(w, err.Error(), http.StatusConflict)
			return
		}
		if errors.Is(err, domain.ErrIdempotencyKeyConflict) {
			h.respondError(w, "Idempotency key conflict: different payload", http.StatusUnprocessableEntity)
			return
		}
		// Security minimum: no leaking of internal errors
		h.respondError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	h.respondJSON(w, withdrawal, http.StatusCreated)
}

func (h *WithdrawalHandler) GetWithdrawal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Simple ID extraction from URL path: /v1/withdrawals/{id}
	idStr := r.URL.Path[len("/v1/withdrawals/"):]
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.respondError(w, "Invalid withdrawal ID", http.StatusBadRequest)
		return
	}

	withdrawal, err := h.svc.GetWithdrawal(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrWithdrawalNotFound) {
			h.respondError(w, "Withdrawal not found", http.StatusNotFound)
			return
		}
		h.respondError(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	h.respondJSON(w, withdrawal, http.StatusOK)
}

func (h *WithdrawalHandler) respondJSON(w http.ResponseWriter, data interface{}, status int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func (h *WithdrawalHandler) respondError(w http.ResponseWriter, message string, status int) {
	h.respondJSON(w, map[string]string{"error": message}, status)
}
