package domain

import (
	"time"

	"github.com/google/uuid"
)

// DomainEvent はドメインイベントの基底インターフェース
type DomainEvent interface {
	EventID() string
	AggregateID() string
	EventType() string
	OccurredAt() time.Time
	Version() int
}

// BaseDomainEvent はドメインイベントの基底実装
type BaseDomainEvent struct {
	eventID     string
	aggregateID string
	eventType   string
	occurredAt  time.Time
	version     int
}

func NewBaseDomainEvent(aggregateID, eventType string, version int) BaseDomainEvent {
	return BaseDomainEvent{
		eventID:     uuid.New().String(),
		aggregateID: aggregateID,
		eventType:   eventType,
		occurredAt:  time.Now().UTC(),
		version:     version,
	}
}

func (e BaseDomainEvent) EventID() string {
	return e.eventID
}

func (e BaseDomainEvent) AggregateID() string {
	return e.aggregateID
}

func (e BaseDomainEvent) EventType() string {
	return e.eventType
}

func (e BaseDomainEvent) OccurredAt() time.Time {
	return e.occurredAt
}

func (e BaseDomainEvent) Version() int {
	return e.version
}
