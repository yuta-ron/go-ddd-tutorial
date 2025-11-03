package application

// OpenAccountCommand は口座開設コマンド
type OpenAccountCommand struct {
	OwnerName      string
	InitialAmount  int64
	Currency       string
}

// DepositMoneyCommand は入金コマンド
type DepositMoneyCommand struct {
	AccountID string
	Amount    int64
	Currency  string
}

// WithdrawMoneyCommand は出金コマンド
type WithdrawMoneyCommand struct {
	AccountID string
	Amount    int64
	Currency  string
}

// CloseAccountCommand は口座閉鎖コマンド
type CloseAccountCommand struct {
	AccountID string
}
