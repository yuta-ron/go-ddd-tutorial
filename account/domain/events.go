package domain

import (
	shareddomain "github.com/yuta-ron/ddd-tutorial/shared/domain"
)

// イベントタイプ定数
const (
	EventTypeAccountOpened   = "AccountOpened"
	EventTypeMoneyDeposited  = "MoneyDeposited"
	EventTypeMoneyWithdrawn  = "MoneyWithdrawn"
	EventTypeAccountClosed   = "AccountClosed"
)

// AccountOpenedEvent は口座開設イベント
type AccountOpenedEvent struct {
	shareddomain.BaseDomainEvent
	OwnerName      string
	InitialDeposit shareddomain.Money
}

func NewAccountOpenedEvent(accountID, ownerName string, initialDeposit shareddomain.Money, version int) *AccountOpenedEvent {
	return &AccountOpenedEvent{
		BaseDomainEvent: shareddomain.NewBaseDomainEvent(accountID, EventTypeAccountOpened, version),
		OwnerName:       ownerName,
		InitialDeposit:  initialDeposit,
	}
}

// MoneyDepositedEvent は入金イベント
type MoneyDepositedEvent struct {
	shareddomain.BaseDomainEvent
	Amount shareddomain.Money
}

func NewMoneyDepositedEvent(accountID string, amount shareddomain.Money, version int) *MoneyDepositedEvent {
	return &MoneyDepositedEvent{
		BaseDomainEvent: shareddomain.NewBaseDomainEvent(accountID, EventTypeMoneyDeposited, version),
		Amount:          amount,
	}
}

// MoneyWithdrawnEvent は出金イベント
type MoneyWithdrawnEvent struct {
	shareddomain.BaseDomainEvent
	Amount shareddomain.Money
}

func NewMoneyWithdrawnEvent(accountID string, amount shareddomain.Money, version int) *MoneyWithdrawnEvent {
	return &MoneyWithdrawnEvent{
		BaseDomainEvent: shareddomain.NewBaseDomainEvent(accountID, EventTypeMoneyWithdrawn, version),
		Amount:          amount,
	}
}

// AccountClosedEvent は口座閉鎖イベント
type AccountClosedEvent struct {
	shareddomain.BaseDomainEvent
}

func NewAccountClosedEvent(accountID string, version int) *AccountClosedEvent {
	return &AccountClosedEvent{
		BaseDomainEvent: shareddomain.NewBaseDomainEvent(accountID, EventTypeAccountClosed, version),
	}
}
