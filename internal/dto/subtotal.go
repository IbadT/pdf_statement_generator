package dto

type SubtotalDTO struct {
	Label  string `json:"label"`
	Amount string `json:"amount"`
	Count  int    `json:"count,omitempty"`
}
