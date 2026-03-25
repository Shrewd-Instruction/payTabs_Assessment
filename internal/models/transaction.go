package models

import "time"

type TransactionType string

const (
	TransactionTypeWithdraw TransactionType = "withdraw"
	TransactionTypeTopup    TransactionType = "topup"
)

type TransactionStatus string

const (
	TransactionStatusSuccess TransactionStatus = "SUCCESS"
	TransactionStatusFailed  TransactionStatus = "FAILED"
)

type Transaction struct {
	TransactionID string            `json:"transactionId"`
	CardNumber    string            `json:"cardNumber"`
	Type          TransactionType   `json:"type"`
	Amount        float64           `json:"amount"`
	Status        TransactionStatus `json:"status"`
	Timestamp     time.Time         `json:"timestamp"`
}

type TransactionRequest struct {
	CardNumber string  `json:"cardNumber"`
	PIN        string  `json:"pin"`
	Type       string  `json:"type"`
	Amount     float64 `json:"amount"`
}

type TransactionResponse struct {
	Status   string  `json:"status"`
	RespCode string  `json:"respCode"`
	Message  string  `json:"message,omitempty"`
	Balance  float64 `json:"balance,omitempty"`
}
