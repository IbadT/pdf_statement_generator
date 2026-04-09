package dto

type DailyBalanceDTO struct {
	Date    string  `json:"date" validate:"required,datetime=2006-01-02"`
	Balance float64 `json:"balance"`
}
