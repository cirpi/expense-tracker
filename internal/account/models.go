package account

type AccountType string

const (
	Asset       = "Asset"
	Income      = "Income"
	Liabilities = "Liabilities"
	Expense     = "Expense"
)

type Account struct {
	Id            string
	Name          string
	Type          string
	ParentAccount string
}
