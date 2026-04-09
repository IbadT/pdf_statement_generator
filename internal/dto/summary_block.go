package dto

type SummaryBlockDTO struct {
	BeginningBalance string `json:"beginningBalance"`
	TotalDeposits    string `json:"totalDeposits"`
	TotalWithdrawals string `json:"totalWithdrawals"`
	EndingBalance    string `json:"endingBalance"`
	DepositsCount    int    `json:"depositsCount"`
	WithdrawalsCount int    `json:"withdrawalsCount"`
}
