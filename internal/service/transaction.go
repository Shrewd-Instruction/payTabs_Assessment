package service

import (
	"errors"
	"time"

	"paytabs/transaction-engine/internal/models"
	"paytabs/transaction-engine/internal/store"
	"paytabs/transaction-engine/internal/utils"
)

const (
	RespSuccess            = "00"
	RespInvalidCard        = "05"
	RespInvalidPIN         = "06"
	RespInsufficientFunds  = "99"
	RespInvalidTransaction = "12"
)

var (
	ErrCardNotFound        = errors.New("invalid card")
	ErrCardBlocked         = errors.New("card is blocked")
	ErrInvalidPIN          = errors.New("invalid PIN")
	ErrInvalidType         = errors.New("invalid transaction type")
	ErrInvalidAmount       = errors.New("amount must be greater than 0")
	ErrInsufficientBalance = errors.New("insufficient balance")
)

type TransactionService struct {
	store *store.Store
}

func New(s *store.Store) *TransactionService {
	return &TransactionService{store: s}
}

func (ts *TransactionService) ProcessTransaction(req models.TransactionRequest) models.TransactionResponse {
	txType := models.TransactionType(req.Type)

	if txType != models.TransactionTypeWithdraw && txType != models.TransactionTypeTopup {
		ts.logFailed(req.CardNumber, txType, req.Amount)
		return failResponse(RespInvalidTransaction, ErrInvalidType.Error())
	}

	if req.Amount <= 0 {
		ts.logFailed(req.CardNumber, txType, req.Amount)
		return failResponse(RespInvalidTransaction, ErrInvalidAmount.Error())
	}

	if ts.store.GetCard(req.CardNumber) == nil {
		ts.logFailed(req.CardNumber, txType, req.Amount)
		return failResponse(RespInvalidCard, "invalid card")
	}

	var newBalance float64

	err := ts.store.WithCardLocked(req.CardNumber, func(card *models.Card) error {
		if card.Status != models.CardStatusActive {
			return ErrCardBlocked
		}
		if card.PINHash != utils.HashPIN(req.PIN) {
			return ErrInvalidPIN
		}
		switch txType {
		case models.TransactionTypeWithdraw:
			if card.Balance < req.Amount {
				return ErrInsufficientBalance
			}
			card.Balance -= req.Amount
		case models.TransactionTypeTopup:
			card.Balance += req.Amount
		}
		newBalance = card.Balance
		return nil
	})

	if err != nil {
		ts.logFailed(req.CardNumber, txType, req.Amount)
		return ts.errorResponse(err)
	}

	ts.logSuccess(req.CardNumber, txType, req.Amount)
	return models.TransactionResponse{
		Status:   string(models.TransactionStatusSuccess),
		RespCode: RespSuccess,
		Balance:  newBalance,
	}
}

func (ts *TransactionService) GetBalance(cardNumber string) (float64, error) {
	card := ts.store.GetCard(cardNumber)
	if card == nil {
		return 0, ErrCardNotFound
	}
	return card.Balance, nil
}

func (ts *TransactionService) GetTransactions(cardNumber string) ([]*models.Transaction, error) {
	if ts.store.GetCard(cardNumber) == nil {
		return nil, ErrCardNotFound
	}
	return ts.store.GetTransactions(cardNumber), nil
}

func (ts *TransactionService) logSuccess(cardNumber string, txType models.TransactionType, amount float64) {
	tx := &models.Transaction{
		TransactionID: ts.store.NextTransactionID(),
		CardNumber:    cardNumber,
		Type:          txType,
		Amount:        amount,
		Status:        models.TransactionStatusSuccess,
		Timestamp:     time.Now(),
	}
	ts.store.AppendTransaction(tx)
}

func (ts *TransactionService) logFailed(cardNumber string, txType models.TransactionType, amount float64) {
	if cardNumber == "" {
		return
	}
	tx := &models.Transaction{
		TransactionID: ts.store.NextTransactionID(),
		CardNumber:    cardNumber,
		Type:          txType,
		Amount:        amount,
		Status:        models.TransactionStatusFailed,
		Timestamp:     time.Now(),
	}
	ts.store.AppendTransaction(tx)
}

func (ts *TransactionService) errorResponse(err error) models.TransactionResponse {
	switch {
	case errors.Is(err, ErrCardNotFound), errors.Is(err, ErrCardBlocked):
		code := RespInvalidCard
		if errors.Is(err, ErrCardBlocked) {
			code = RespInvalidCard
		}
		return failResponse(code, "invalid card")
	case errors.Is(err, ErrInvalidPIN):
		return failResponse(RespInvalidPIN, "invalid PIN")
	case errors.Is(err, ErrInsufficientBalance):
		return failResponse(RespInsufficientFunds, "insufficient balance")
	default:
		return failResponse(RespInvalidTransaction, err.Error())
	}
}

func failResponse(respCode, message string) models.TransactionResponse {
	return models.TransactionResponse{
		Status:   string(models.TransactionStatusFailed),
		RespCode: respCode,
		Message:  message,
	}
}
