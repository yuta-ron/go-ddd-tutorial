package infrastructure

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/yuta-ron/ddd-tutorial/shared/domain"
	"github.com/yuta-ron/ddd-tutorial/shared/infrastructure"
)

// PostgresEventStore はPostgreSQLベースのイベントストア
type PostgresEventStore struct {
	db         *sql.DB
	serializer infrastructure.EventSerializer
}

func NewPostgresEventStore(db *sql.DB, serializer infrastructure.EventSerializer) *PostgresEventStore {
	return &PostgresEventStore{
		db:         db,
		serializer: serializer,
	}
}

// SaveEvents はイベントを保存する
func (s *PostgresEventStore) SaveEvents(ctx context.Context, aggregateID string, events []domain.DomainEvent, expectedVersion int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// 楽観的ロック: 現在のバージョンをチェック
	var currentVersion int
	err = tx.QueryRowContext(ctx,
		"SELECT COALESCE(MAX(version), 0) FROM events WHERE aggregate_id = $1",
		aggregateID,
	).Scan(&currentVersion)
	if err != nil {
		return err
	}

	if currentVersion != expectedVersion {
		return errors.New("concurrency conflict: version mismatch")
	}

	// イベントを保存
	for _, event := range events {
		data, err := s.serializer.Serialize(event)
		if err != nil {
			return err
		}

		_, err = tx.ExecContext(ctx,
			`INSERT INTO events (event_id, aggregate_id, event_type, event_data, version, occurred_at)
			 VALUES ($1, $2, $3, $4, $5, $6)`,
			event.EventID(),
			event.AggregateID(),
			event.EventType(),
			data,
			event.Version(),
			event.OccurredAt(),
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// LoadEvents は集約IDに紐づくイベントを全て読み込む
func (s *PostgresEventStore) LoadEvents(ctx context.Context, aggregateID string) ([]domain.DomainEvent, error) {
	return s.LoadEventsFromVersion(ctx, aggregateID, 0)
}

// LoadEventsFromVersion は指定バージョン以降のイベントを読み込む
func (s *PostgresEventStore) LoadEventsFromVersion(ctx context.Context, aggregateID string, fromVersion int) ([]domain.DomainEvent, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT event_type, event_data
		 FROM events
		 WHERE aggregate_id = $1 AND version > $2
		 ORDER BY version ASC`,
		aggregateID,
		fromVersion,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []domain.DomainEvent
	for rows.Next() {
		var eventType string
		var eventData []byte

		if err := rows.Scan(&eventType, &eventData); err != nil {
			return nil, err
		}

		event, err := s.serializer.Deserialize(eventType, eventData)
		if err != nil {
			return nil, fmt.Errorf("failed to deserialize event: %w", err)
		}

		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}
