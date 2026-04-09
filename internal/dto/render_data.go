package dto

import "time"

type RenderDataDTO struct {
	BankID      string    `json:"bankId"`
	Template    string    `json:"template"`
	GeneratedAt time.Time `json:"generatedAt"`
	Pages       []PageDTO `json:"pages"`
}
