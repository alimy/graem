package model

import "time"

type StarsTransaction struct {
	ID          string
	Amount      int64
	Date        time.Time
	Title       string
	Description string
	Refund      bool
	Pending     bool
	Failed      bool
}

type PremiumOption struct {
	Months   int
	Currency string
	Amount   int64
	Current  bool
}

type StarsState struct {
	Balance      int64
	Transactions []StarsTransaction
	PremiumText  string
	Premium      []PremiumOption
}
