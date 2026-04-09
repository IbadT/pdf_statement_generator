package dto

type TransactionDTO struct {
	ID           string  `json:"id" validate:"required"`
	Date         string  `json:"date" validate:"required,datetime=2006-01-02T15:04:05Z"`
	PostingDate  string  `json:"postingDate" validate:"required,datetime=2006-01-02"`
	Type         string  `json:"type" validate:"required,oneof=income expense"`
	Category     string  `json:"category"`
	Method       string  `json:"method" validate:"required"`
	Amount       float64 `json:"amount"`
	BalanceAfter float64 `json:"balanceAfter"`
	Description  string  `json:"description"`
	IsManual     bool    `json:"isManual"`
}
