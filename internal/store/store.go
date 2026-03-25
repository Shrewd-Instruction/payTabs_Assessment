package store

import (
	"fmt"
	"sync"
	"time"

	"paytabs/transaction-engine/internal/models"
	"paytabs/transaction-engine/internal/utils"
)

type Store struct {
	mu           sync.RWMutex
	cards        map[string]*models.Card
	transactions map[string][]*models.Transaction
	txCounter    uint64
}

func New() *Store {
	s := &Store{
		cards:        make(map[string]*models.Card),
		transactions: make(map[string][]*models.Transaction),
	}
	s.seed()
	return s
}

func (s *Store) seed() {
	seeded := []struct {
		number  string
		holder  string
		pin     string
		balance float64
		status  models.CardStatus
	}{
		{"4716284539172073", "Steve", "1125", 1000, models.CardStatusActive},
		{"4987654321098765", "Lisa", "5678", 2500, models.CardStatusActive},
		{"4000000000000001", "MS Virat", "0000", 500, models.CardStatusActive},
		{"4000000000000002", "Sachin", "9999", 750, models.CardStatusBlocked},
	}

	for _, c := range seeded {
		s.cards[c.number] = &models.Card{
			CardNumber: c.number,
			CardHolder: c.holder,
			PINHash:    utils.HashPIN(c.pin),
			Balance:    c.balance,
			Status:     c.status,
		}
	}
}

func (s *Store) GetCard(cardNumber string) *models.Card {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cards[cardNumber]
}

func (s *Store) UpdateBalance(cardNumber string, newBalance float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if card, ok := s.cards[cardNumber]; ok {
		card.Balance = newBalance
	}
}

func (s *Store) AppendTransaction(tx *models.Transaction) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.transactions[tx.CardNumber] = append(s.transactions[tx.CardNumber], tx)
}

func (s *Store) GetTransactions(cardNumber string) []*models.Transaction {
	s.mu.RLock()
	defer s.mu.RUnlock()
	src := s.transactions[cardNumber]
	out := make([]*models.Transaction, len(src))
	copy(out, src)
	return out
}

func (s *Store) NextTransactionID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.txCounter++
	return fmt.Sprintf("TXN-%s-%06d", time.Now().Format("20060102"), s.txCounter)
}

func (s *Store) WithCardLocked(cardNumber string, fn func(card *models.Card) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	card, ok := s.cards[cardNumber]
	if !ok {
		return fmt.Errorf("card not found")
	}
	return fn(card)
}
