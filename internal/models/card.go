package models

type CardStatus string

const (
	CardStatusActive  CardStatus = "ACTIVE"
	CardStatusBlocked CardStatus = "BLOCKED"
)

type Card struct {
	CardNumber string     `json:"cardNumber"`
	CardHolder string     `json:"cardHolder"`
	PINHash    string     `json:"-"`
	Balance    float64    `json:"balance"`
	Status     CardStatus `json:"status"`
}
