package service_test

import (
	"testing"

	"paytabs/transaction-engine/internal/models"
	"paytabs/transaction-engine/internal/service"
	"paytabs/transaction-engine/internal/store"
)

func newSvc() *service.TransactionService {
	return service.New(store.New())
}

func TestWithdrawSuccess(t *testing.T) {
	svc := newSvc()
	resp := svc.ProcessTransaction(models.TransactionRequest{
		CardNumber: "4716284539172073",
		PIN:        "1125",
		Type:       "withdraw",
		Amount:     200,
	})
	assertSuccess(t, resp)
	if resp.Balance != 800 {
		t.Errorf("expected balance 800, got %.2f", resp.Balance)
	}
}

func TestTopupSuccess(t *testing.T) {
	svc := newSvc()
	resp := svc.ProcessTransaction(models.TransactionRequest{
		CardNumber: "4716284539172073",
		PIN:        "1125",
		Type:       "topup",
		Amount:     500,
	})
	assertSuccess(t, resp)
	if resp.Balance != 1500 {
		t.Errorf("expected balance 1500, got %.2f", resp.Balance)
	}
}

func TestGetBalanceSuccess(t *testing.T) {
	svc := newSvc()
	bal, err := svc.GetBalance("4716284539172073")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if bal != 1000 {
		t.Errorf("expected balance 1000, got %.2f", bal)
	}
}

func TestGetTransactionsSuccess(t *testing.T) {
	svc := newSvc()
	svc.ProcessTransaction(models.TransactionRequest{
		CardNumber: "4716284539172073",
		PIN:        "1125",
		Type:       "withdraw",
		Amount:     100,
	})
	txns, err := svc.GetTransactions("4716284539172073")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(txns) == 0 {
		t.Error("expected at least one transaction in history")
	}
}

func TestInvalidCard(t *testing.T) {
	svc := newSvc()
	resp := svc.ProcessTransaction(models.TransactionRequest{
		CardNumber: "0000000000000000",
		PIN:        "1234",
		Type:       "withdraw",
		Amount:     100,
	})
	assertFailed(t, resp)
	assertRespCode(t, resp, service.RespInvalidCard)
}

func TestBlockedCard(t *testing.T) {
	svc := newSvc()
	resp := svc.ProcessTransaction(models.TransactionRequest{
		CardNumber: "4000000000000002",
		PIN:        "9999",
		Type:       "withdraw",
		Amount:     100,
	})
	assertFailed(t, resp)
	assertRespCode(t, resp, service.RespInvalidCard)
}

func TestInvalidPIN(t *testing.T) {
	svc := newSvc()
	resp := svc.ProcessTransaction(models.TransactionRequest{
		CardNumber: "4716284539172073",
		PIN:        "wrong",
		Type:       "withdraw",
		Amount:     100,
	})
	assertFailed(t, resp)
	assertRespCode(t, resp, service.RespInvalidPIN)
}

func TestInsufficientBalance(t *testing.T) {
	svc := newSvc()
	resp := svc.ProcessTransaction(models.TransactionRequest{
		CardNumber: "4716284539172073",
		PIN:        "1125",
		Type:       "withdraw",
		Amount:     9999,
	})
	assertFailed(t, resp)
	assertRespCode(t, resp, service.RespInsufficientFunds)
}

func TestInvalidTransactionType(t *testing.T) {
	svc := newSvc()
	resp := svc.ProcessTransaction(models.TransactionRequest{
		CardNumber: "4716284539172073",
		PIN:        "1125",
		Type:       "transfer",
		Amount:     100,
	})
	assertFailed(t, resp)
	assertRespCode(t, resp, service.RespInvalidTransaction)
}

func TestZeroAmount(t *testing.T) {
	svc := newSvc()
	resp := svc.ProcessTransaction(models.TransactionRequest{
		CardNumber: "4716284539172073",
		PIN:        "1125",
		Type:       "withdraw",
		Amount:     0,
	})
	assertFailed(t, resp)
	assertRespCode(t, resp, service.RespInvalidTransaction)
}

func TestNegativeAmount(t *testing.T) {
	svc := newSvc()
	resp := svc.ProcessTransaction(models.TransactionRequest{
		CardNumber: "4716284539172073",
		PIN:        "1125",
		Type:       "topup",
		Amount:     -50,
	})
	assertFailed(t, resp)
	assertRespCode(t, resp, service.RespInvalidTransaction)
}

func TestGetBalanceInvalidCard(t *testing.T) {
	svc := newSvc()
	_, err := svc.GetBalance("9999999999999999")
	if err == nil {
		t.Error("expected error for unknown card, got nil")
	}
}

func TestConcurrentWithdrawals(t *testing.T) {
	svc := newSvc()
	results := make(chan models.TransactionResponse, 10)

	for i := 0; i < 10; i++ {
		go func() {
			results <- svc.ProcessTransaction(models.TransactionRequest{
				CardNumber: "4716284539172073",
				PIN:        "1125",
				Type:       "withdraw",
				Amount:     150,
			})
		}()
	}

	successes := 0
	for i := 0; i < 10; i++ {
		r := <-results
		if r.Status == string(models.TransactionStatusSuccess) {
			successes++
		}
	}

	if successes > 6 {
		t.Errorf("too many successful withdrawals: %d (max expected 6)", successes)
	}

	bal, _ := svc.GetBalance("4716284539172073")
	if bal < 0 {
		t.Errorf("balance must never go negative, got %.2f", bal)
	}
}

func assertSuccess(t *testing.T, r models.TransactionResponse) {
	t.Helper()
	if r.Status != string(models.TransactionStatusSuccess) {
		t.Errorf("expected SUCCESS, got %s (code=%s, msg=%s)", r.Status, r.RespCode, r.Message)
	}
}

func assertFailed(t *testing.T, r models.TransactionResponse) {
	t.Helper()
	if r.Status != string(models.TransactionStatusFailed) {
		t.Errorf("expected FAILED, got %s", r.Status)
	}
}

func assertRespCode(t *testing.T, r models.TransactionResponse, code string) {
	t.Helper()
	if r.RespCode != code {
		t.Errorf("expected respCode %s, got %s", code, r.RespCode)
	}
}
