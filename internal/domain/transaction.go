package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type Transaction struct {
	ID           string
	Date         time.Time
	PostingDate  time.Time
	Type         TransactionType // income | expose
	Category     string
	Method       PaymentMethod // ACH | card | wire | check
	Amount       decimal.Decimal
	BalanceAfter decimal.Decimal
	Description  string
	IsManual     bool
}
