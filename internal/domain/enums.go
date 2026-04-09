package domain

type TransactionType string

const (
	TransactionTypeIncome  TransactionType = "income"
	TransactionTypeExpense TransactionType = "expense"
)

type PaymentMethod string

const (
	PaymentMethodACH   PaymentMethod = "ACH"
	PaymentMethodCard  PaymentMethod = "card"
	PaymentMethodWire  PaymentMethod = "wire"
	PaymentMethodCheck PaymentMethod = "check"
)
