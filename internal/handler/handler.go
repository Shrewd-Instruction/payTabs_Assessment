package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"paytabs/transaction-engine/internal/models"
	"paytabs/transaction-engine/internal/service"
	"paytabs/transaction-engine/internal/utils"
)

type Handler struct {
	svc *service.TransactionService
}

func New(svc *service.TransactionService) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/transaction", h.Transaction)
	mux.HandleFunc("/api/card/balance/", h.GetBalance)
	mux.HandleFunc("/api/card/transactions/", h.GetTransactions)
	mux.HandleFunc("/health", h.Health)
}

func (h *Handler) Transaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.JSON(w, http.StatusMethodNotAllowed, map[string]string{"message": "method not allowed"})
		return
	}

	var req models.TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.JSON(w, http.StatusBadRequest, map[string]string{"message": "invalid request body"})
		return
	}

	resp := h.svc.ProcessTransaction(req)

	httpStatus := http.StatusOK
	if resp.Status == string(models.TransactionStatusFailed) {
		httpStatus = http.StatusUnprocessableEntity
	}
	utils.JSON(w, httpStatus, resp)
}

func (h *Handler) GetBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.JSON(w, http.StatusMethodNotAllowed, map[string]string{"message": "method not allowed"})
		return
	}

	cardNumber := strings.TrimPrefix(r.URL.Path, "/api/card/balance/")
	if cardNumber == "" {
		utils.JSON(w, http.StatusBadRequest, map[string]string{"message": "card number is required"})
		return
	}

	balance, err := h.svc.GetBalance(cardNumber)
	if err != nil {
		utils.JSON(w, http.StatusNotFound, map[string]string{
			"status":   "FAILED",
			"respCode": service.RespInvalidCard,
			"message":  "invalid card",
		})
		return
	}

	utils.JSON(w, http.StatusOK, map[string]any{
		"status":     "SUCCESS",
		"respCode":   service.RespSuccess,
		"cardNumber": cardNumber,
		"balance":    balance,
	})
}

func (h *Handler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.JSON(w, http.StatusMethodNotAllowed, map[string]string{"message": "method not allowed"})
		return
	}

	cardNumber := strings.TrimPrefix(r.URL.Path, "/api/card/transactions/")
	if cardNumber == "" {
		utils.JSON(w, http.StatusBadRequest, map[string]string{"message": "card number is required"})
		return
	}

	txns, err := h.svc.GetTransactions(cardNumber)
	if err != nil {
		utils.JSON(w, http.StatusNotFound, map[string]string{
			"status":   "FAILED",
			"respCode": service.RespInvalidCard,
			"message":  "invalid card",
		})
		return
	}

	utils.JSON(w, http.StatusOK, map[string]any{
		"status":       "SUCCESS",
		"respCode":     service.RespSuccess,
		"cardNumber":   cardNumber,
		"transactions": txns,
	})
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	utils.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
