package dto

type MaskaInputDTO struct {
	BankID         string             `json:"bankId" validate:"required"`
	Company        CompanyDTO         `json:"company" validate:"required"`
	Period         PeriodDTO          `json:"period" validate:"required"`
	Transactions   []TransactionDTO   `json:"transactions" validate:"required,min=1"`
	Summary        SummaryDTO         `json:"summary" validate:"required"`
	DailyBalances  []DailyBalanceDTO  `json:"dailyBalances" validate:"required"`
	ForwardingInfo *ForwardingInfoDTO `json:"forwardingInfo,omitempty"`
}
