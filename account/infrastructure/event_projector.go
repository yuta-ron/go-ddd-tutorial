package infrastructure

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/yuta-ron/ddd-tutorial/account/domain"
	shareddomain "github.com/yuta-ron/ddd-tutorial/shared/domain"
)

// EventProjector はイベントからリードモデルを更新するプロジェクター
// Event Sourcing における投影 (Projection) を担当
type EventProjector struct {
	db *sql.DB
}

func NewEventProjector(db *sql.DB) *EventProjector {
	return &EventProjector{
		db: db,
	}
}

// Project はイベントをリードモデルに投影する
func (p *EventProjector) Project(ctx context.Context, event shareddomain.DomainEvent) error {
	switch e := event.(type) {
	case *domain.AccountOpenedEvent:
		return p.projectAccountOpened(ctx, e)
	case *domain.MoneyDepositedEvent:
		return p.projectMoneyDeposited(ctx, e)
	case *domain.MoneyWithdrawnEvent:
		return p.projectMoneyWithdrawn(ctx, e)
	case *domain.AccountClosedEvent:
		return p.projectAccountClosed(ctx, e)
	default:
		return fmt.Errorf("unknown event type: %s", event.EventType())
	}
}

func (p *EventProjector) projectAccountOpened(ctx context.Context, event *domain.AccountOpenedEvent) error {
	_, err := p.db.ExecContext(ctx,
		`INSERT INTO account_read_model (account_id, owner_name, balance, currency, status)
		 VALUES ($1, $2, $3, $4, $5)`,
		event.AggregateID(),
		event.OwnerName,
		event.InitialDeposit.Amount(),
		event.InitialDeposit.Currency(),
		string(domain.AccountStatusActive),
	)
	return err
}

func (p *EventProjector) projectMoneyDeposited(ctx context.Context, event *domain.MoneyDepositedEvent) error {
	_, err := p.db.ExecContext(ctx,
		`UPDATE account_read_model
		 SET balance = balance + $1
		 WHERE account_id = $2`,
		event.Amount.Amount(),
		event.AggregateID(),
	)
	return err
}

func (p *EventProjector) projectMoneyWithdrawn(ctx context.Context, event *domain.MoneyWithdrawnEvent) error {
	_, err := p.db.ExecContext(ctx,
		`UPDATE account_read_model
		 SET balance = balance - $1
		 WHERE account_id = $2`,
		event.Amount.Amount(),
		event.AggregateID(),
	)
	return err
}

func (p *EventProjector) projectAccountClosed(ctx context.Context, event *domain.AccountClosedEvent) error {
	_, err := p.db.ExecContext(ctx,
		`UPDATE account_read_model
		 SET status = $1
		 WHERE account_id = $2`,
		string(domain.AccountStatusClosed),
		event.AggregateID(),
	)
	return err
}
