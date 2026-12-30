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

type StarsTopup struct {
	Stars    int64
	Currency string
	Amount   int64
}

type PremiumOption struct {
	Months   int
	Currency string
	Amount   int64
	BotURL   string
	Current  bool
}

type StarsState struct {
	Balance      int64
	TonBalance   int64
	Transactions []StarsTransaction
	Topup        []StarsTopup
	PremiumText  string
	Premium      []PremiumOption
}
