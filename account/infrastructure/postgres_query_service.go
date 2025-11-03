package infrastructure

import (
	"context"
	"database/sql"

	"github.com/yuta-ron/ddd-tutorial/account/application"
)

// PostgresAccountQueryService はPostgreSQLベースの口座クエリサービス
// リードモデル (account_read_model テーブル) から読み取る
type PostgresAccountQueryService struct {
	db *sql.DB
}

func NewPostgresAccountQueryService(db *sql.DB) *PostgresAccountQueryService {
	return &PostgresAccountQueryService{
		db: db,
	}
}

// FindByID は口座IDで口座情報を取得する
func (s *PostgresAccountQueryService) FindByID(ctx context.Context, accountID string) (*application.AccountDTO, error) {
	var dto application.AccountDTO

	err := s.db.QueryRowContext(ctx,
		`SELECT account_id, owner_name, balance, currency, status
		 FROM account_read_model
		 WHERE account_id = $1`,
		accountID,
	).Scan(&dto.AccountID, &dto.OwnerName, &dto.Balance, &dto.Currency, &dto.Status)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &dto, nil
}

// FindAll は全ての口座情報を取得する
func (s *PostgresAccountQueryService) FindAll(ctx context.Context) ([]*application.AccountDTO, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT account_id, owner_name, balance, currency, status
		 FROM account_read_model
		 ORDER BY account_id`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dtos []*application.AccountDTO
	for rows.Next() {
		var dto application.AccountDTO
		if err := rows.Scan(&dto.AccountID, &dto.OwnerName, &dto.Balance, &dto.Currency, &dto.Status); err != nil {
			return nil, err
		}
		dtos = append(dtos, &dto)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return dtos, nil
}
