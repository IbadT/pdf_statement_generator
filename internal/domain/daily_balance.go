package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type DailyBalance struct {
	Date    time.Time
	Balance decimal.Decimal
}
