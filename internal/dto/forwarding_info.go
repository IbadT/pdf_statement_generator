package dto

type ForwardingInfoDTO struct {
	AssociatedCard    string          `json:"associatedCard"`
	OwnerName         string          `json:"ownerName"`
	CompanyName       string          `json:"companyName"`
	CustomCustomers   []string        `json:"customCustomers"`
	CustomContractors []ContractorDTO `json:"customContractors"`
}
