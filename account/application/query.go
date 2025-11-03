package application

// AccountDTO は口座のデータ転送オブジェクト
type AccountDTO struct {
	AccountID string
	OwnerName string
	Balance   int64
	Currency  string
	Status    string
}
