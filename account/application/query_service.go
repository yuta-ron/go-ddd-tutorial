package application

import "context"

// AccountQueryService は口座クエリサービスのインターフェース
// CQRS パターンに基づき、読み取り専用モデルから取得
type AccountQueryService interface {
	// FindByID は口座IDで口座情報を取得する
	FindByID(ctx context.Context, accountID string) (*AccountDTO, error)

	// FindAll は全ての口座情報を取得する
	FindAll(ctx context.Context) ([]*AccountDTO, error)
}
