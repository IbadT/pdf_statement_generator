package domain

type Statement struct {
	BankID         string
	Company        Company
	Period         Period
	Transactions   []Transaction
	Summary        Summary
	DailyBalances  []DailyBalance
	ForwardingInfo *ForwardingInfo
}
