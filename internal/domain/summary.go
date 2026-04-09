package domain

import "github.com/shopspring/decimal"

type Summary struct {
	InitialBalance decimal.Decimal
	FinalBalance   decimal.Decimal
	TotaoRevenue   decimal.Decimal
	TotalExpenses  decimal.Decimal
	NetProfit      decimal.Decimal
}
