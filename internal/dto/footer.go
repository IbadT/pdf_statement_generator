package dto

type FooterDTO struct {
	PageLabel  string `json:"pageLabel"`  // "Page 1 of 3"
	Disclaimer string `json:"disclaimer"` // "Member FDIC..."
}
