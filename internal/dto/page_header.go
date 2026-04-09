package dto

type PageHeaderDTO struct {
	BankName        string `json:"bankName"`
	BankLogo        string `json:"bankLogo"`
	AccountNumber   string `json:"accountNumber"`
	RoutingNumber   string `json:"routingNumber"`
	OwnerName       string `json:"ownerName"`
	CompanyName     string `json:"companyName"`
	StatementPeriod string `json:"statementPeriod"`
}
