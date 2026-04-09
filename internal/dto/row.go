package dto

type RowDTO struct {
	Date        string   `json:"date"`        // "01/03" — уже отформатирована
	Description []string `json:"description"` // ["line1", "line2"] — массив строк
	Amount      string   `json:"amount"`      // "24,800.00" — уже отформатирована
	Balance     string   `json:"balance"`     // "74,800.00" или ""
	RowSpan     int      `json:"rowSpan"`     // сколько строк занимает (1-5)
}
