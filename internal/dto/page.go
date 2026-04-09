package dto

type PageDTO struct {
	PageNumber   int              `json:"pageNumber"`
	TotalPages   int              `json:"totalPages"`
	IsFirstPage  bool             `json:"isFirstPage"`
	IsLastPage   bool             `json:"isLastPage"`
	Header       PageHeaderDTO    `json:"header"`
	SummaryBlock *SummaryBlockDTO `json:"summaryBlock,omitempty"`
	Sections     []SectionDTO     `json:"sections"`
	Footer       FooterDTO        `json:"footer"`
}
