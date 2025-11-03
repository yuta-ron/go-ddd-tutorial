package infrastructure

import (
	"context"

	"github.com/yuta-ron/ddd-tutorial/shared/domain"
)

// EventStore はイベントストアのインターフェース
type EventStore interface {
	// SaveEvents はイベントを保存する
	SaveEvents(ctx context.Context, aggregateID string, events []domain.DomainEvent, expectedVersion int) error

	// LoadEvents は集約IDに紐づくイベントを全て読み込む
	LoadEvents(ctx context.Context, aggregateID string) ([]domain.DomainEvent, error)

	// LoadEventsFromVersion は指定バージョン以降のイベントを読み込む
	LoadEventsFromVersion(ctx context.Context, aggregateID string, fromVersion int) ([]domain.DomainEvent, error)
}

// EventSerializer はイベントのシリアライズ/デシリアライズを行う
type EventSerializer interface {
	Serialize(event domain.DomainEvent) ([]byte, error)
	Deserialize(eventType string, data []byte) (domain.DomainEvent, error)
}
