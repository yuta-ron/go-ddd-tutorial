package domain

// AggregateRoot は集約ルートの基底インターフェース
type AggregateRoot interface {
	ID() string
	Version() int
	UncommittedEvents() []DomainEvent
	MarkEventsAsCommitted()
}

// BaseAggregateRoot は集約ルートの基底実装
type BaseAggregateRoot struct {
	id                string
	version           int
	uncommittedEvents []DomainEvent
}

func NewBaseAggregateRoot(id string) BaseAggregateRoot {
	return BaseAggregateRoot{
		id:                id,
		version:           0,
		uncommittedEvents: make([]DomainEvent, 0),
	}
}

func (a *BaseAggregateRoot) ID() string {
	return a.id
}

func (a *BaseAggregateRoot) Version() int {
	return a.version
}

func (a *BaseAggregateRoot) UncommittedEvents() []DomainEvent {
	return a.uncommittedEvents
}

func (a *BaseAggregateRoot) MarkEventsAsCommitted() {
	a.uncommittedEvents = make([]DomainEvent, 0)
}

func (a *BaseAggregateRoot) RaiseEvent(event DomainEvent) {
	a.uncommittedEvents = append(a.uncommittedEvents, event)
	a.version++
}

func (a *BaseAggregateRoot) SetVersion(version int) {
	a.version = version
}
