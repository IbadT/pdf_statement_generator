package dto

type CompanyDTO struct {
	Name          string `json:"name" validate:"required"`
	OwnerName     string `json:"ownerName" validate:"required"`
	AccountNumber string `json:"accountNumber" validate:"required"`
	RoutingNumber string `json:"routingNumber" validate:"required"`
}
