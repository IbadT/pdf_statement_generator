package dto

type SectionDTO struct {
	ID             string       `json:"id"`
	Title          string       `json:"title"`
	IsContinuation bool         `json:"isContinuation"` // true если "(continued)"
	Rows           []RowDTO     `json:"rows"`
	Subtotal       *SubtotalDTO `json:"subtotal,omitempty"`
}
