package domain

import "context"

// AccountRepository は口座リポジトリのインターフェース
type AccountRepository interface {
	// Save は口座を保存する (Event Sourcing)
	Save(ctx context.Context, account *Account) error

	// FindByID は口座IDで口座を取得する
	FindByID(ctx context.Context, accountID string) (*Account, error)

	// ExistsByID は口座が存在するかチェックする
	ExistsByID(ctx context.Context, accountID string) (bool, error)
}
