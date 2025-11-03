package infrastructure

import (
	"context"
	"errors"

	"github.com/yuta-ron/ddd-tutorial/account/domain"
	"github.com/yuta-ron/ddd-tutorial/shared/infrastructure"
)

// EventSourcedAccountRepository はEvent Sourcingベースの口座リポジトリ
type EventSourcedAccountRepository struct {
	eventStore infrastructure.EventStore
}

func NewEventSourcedAccountRepository(eventStore infrastructure.EventStore) *EventSourcedAccountRepository {
	return &EventSourcedAccountRepository{
		eventStore: eventStore,
	}
}

// Save は口座を保存する (イベントを保存)
func (r *EventSourcedAccountRepository) Save(ctx context.Context, account *domain.Account) error {
	uncommittedEvents := account.UncommittedEvents()
	if len(uncommittedEvents) == 0 {
		return nil // 変更がない場合は何もしない
	}

	// イベントストアに保存
	// expectedVersion は最後にコミットされたバージョン
	expectedVersion := account.Version() - len(uncommittedEvents)
	if err := r.eventStore.SaveEvents(ctx, account.ID(), uncommittedEvents, expectedVersion); err != nil {
		return err
	}

	// イベントをコミット済みとしてマーク
	account.MarkEventsAsCommitted()

	return nil
}

// FindByID は口座IDで口座を取得する (イベントから再構築)
func (r *EventSourcedAccountRepository) FindByID(ctx context.Context, accountID string) (*domain.Account, error) {
	// イベントストアから全イベントを読み込む
	events, err := r.eventStore.LoadEvents(ctx, accountID)
	if err != nil {
		return nil, err
	}

	if len(events) == 0 {
		return nil, nil // 口座が存在しない
	}

	// イベントから集約を再構築
	account, err := domain.Reconstruct(events)
	if err != nil {
		return nil, err
	}

	return account, nil
}

// ExistsByID は口座が存在するかチェックする
func (r *EventSourcedAccountRepository) ExistsByID(ctx context.Context, accountID string) (bool, error) {
	events, err := r.eventStore.LoadEvents(ctx, accountID)
	if err != nil {
		return false, err
	}

	return len(events) > 0, nil
}
