package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"paytabs/transaction-engine/internal/handler"
	"paytabs/transaction-engine/internal/service"
	"paytabs/transaction-engine/internal/store"
)

func newTestServer() *httptest.Server {
	svc := service.New(store.New())
	h := handler.New(svc)
	mux := http.NewServeMux()
	h.RegisterRoutes(mux)
	return httptest.NewServer(mux)
}

func TestTransactionEndpointSuccess(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	body, _ := json.Marshal(map[string]any{
		"cardNumber": "4716284539172073",
		"pin":        "1125",
		"type":       "withdraw",
		"amount":     200,
	})

	resp, err := http.Post(srv.URL+"/api/transaction", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var result map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&result)
	if result["status"] != "SUCCESS" {
		t.Errorf("expected SUCCESS, got %v", result["status"])
	}
	if result["respCode"] != "00" {
		t.Errorf("expected respCode 00, got %v", result["respCode"])
	}
}

func TestTransactionEndpointInvalidPIN(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	body, _ := json.Marshal(map[string]any{
		"cardNumber": "4716284539172073",
		"pin":        "0000",
		"type":       "withdraw",
		"amount":     100,
	})

	resp, err := http.Post(srv.URL+"/api/transaction", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	var result map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&result)
	if result["respCode"] != "06" {
		t.Errorf("expected respCode 06, got %v", result["respCode"])
	}
}

func TestTransactionEndpointWrongMethod(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/transaction")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", resp.StatusCode)
	}
}

func TestGetBalanceEndpoint(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/card/balance/4716284539172073")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var result map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&result)
	if result["balance"] != float64(1000) {
		t.Errorf("expected balance 1000, got %v", result["balance"])
	}
}

func TestGetBalanceEndpointNotFound(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/card/balance/9999999999999999")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("expected 404, got %d", resp.StatusCode)
	}
}

func TestGetTransactionsEndpoint(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	// First, make a transaction so history is non-empty.
	body, _ := json.Marshal(map[string]any{
		"cardNumber": "4716284539172073",
		"pin":        "1125",
		"type":       "topup",
		"amount":     50,
	})
	_, _ = http.Post(srv.URL+"/api/transaction", "application/json", bytes.NewReader(body))

	resp, err := http.Get(srv.URL + "/api/card/transactions/4716284539172073")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	var result map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&result)
	txns, ok := result["transactions"].([]any)
	if !ok || len(txns) == 0 {
		t.Error("expected non-empty transactions array")
	}
}

func TestHealthEndpoint(t *testing.T) {
	srv := newTestServer()
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/health")
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}
