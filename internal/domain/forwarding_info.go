package domain

type ForwardingInfo struct {
	AssociatedCard    string
	OwnerName         string
	CompanyName       string
	CustomCustomers   []string
	CustomContractors []Contractor
}

type Contractor struct {
	TransactionType string
	Name            string
}
