package dto

// BankInfoDTO - информация о банке для API /banks
type BankInfoDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// BankListResponse - ответ списка банков
type BankListResponse struct {
	Banks []BankInfoDTO `json:"banks"`
}

// ErrorDTO - структура ошибки
type ErrorDTO struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PDFResponse - ответ с PDF
type PDFResponse struct {
	PDFData []byte    `json:"-"` // binary, не сериализуется в JSON
	Error   *ErrorDTO `json:"error,omitempty"`
}
