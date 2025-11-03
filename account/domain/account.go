package domain

import (
	"errors"

	"github.com/google/uuid"
	shareddomain "github.com/yuta-ron/ddd-tutorial/shared/domain"
)

// Account は銀行口座の集約ルート
type Account struct {
	shareddomain.BaseAggregateRoot
	ownerName string
	balance   shareddomain.Money
	status    AccountStatus
}

// AccountStatus は口座のステータス
type AccountStatus string

const (
	AccountStatusActive  AccountStatus = "ACTIVE"
	AccountStatusClosed  AccountStatus = "CLOSED"
	AccountStatusFrozen  AccountStatus = "FROZEN"
)

// NewAccount は新規口座を作成する
func NewAccount(ownerName string, initialDeposit shareddomain.Money) (*Account, error) {
	if ownerName == "" {
		return nil, errors.New("owner name must not be empty")
	}

	// 初期入金額は0以上でなければならない
	zero, _ := shareddomain.NewMoney(0, initialDeposit.Currency())
	if !initialDeposit.IsGreaterThanOrEqual(zero) {
		return nil, errors.New("initial deposit must be non-negative")
	}

	accountID := uuid.New().String()
	account := &Account{
		BaseAggregateRoot: shareddomain.NewBaseAggregateRoot(accountID),
	}

	// ドメインイベントを発行
	event := NewAccountOpenedEvent(accountID, ownerName, initialDeposit, 1)
	account.Apply(event)
	account.RaiseEvent(event)

	return account, nil
}

// Reconstruct はイベントから口座を再構築する (Event Sourcing)
func Reconstruct(events []shareddomain.DomainEvent) (*Account, error) {
	if len(events) == 0 {
		return nil, errors.New("no events to reconstruct account")
	}

	account := &Account{}
	for _, event := range events {
		account.Apply(event)
		account.SetVersion(event.Version())
	}

	return account, nil
}

// Apply はイベントを適用して状態を変更する
func (a *Account) Apply(event shareddomain.DomainEvent) {
	switch e := event.(type) {
	case *AccountOpenedEvent:
		a.BaseAggregateRoot = shareddomain.NewBaseAggregateRoot(e.AggregateID())
		a.ownerName = e.OwnerName
		a.balance = e.InitialDeposit
		a.status = AccountStatusActive
	case *MoneyDepositedEvent:
		newBalance, _ := a.balance.Add(e.Amount)
		a.balance = newBalance
	case *MoneyWithdrawnEvent:
		newBalance, _ := a.balance.Subtract(e.Amount)
		a.balance = newBalance
	case *AccountClosedEvent:
		a.status = AccountStatusClosed
	}
}

// Deposit は入金を行う
func (a *Account) Deposit(amount shareddomain.Money) error {
	if a.status != AccountStatusActive {
		return errors.New("account is not active")
	}

	if amount.Currency() != a.balance.Currency() {
		return errors.New("currency mismatch")
	}

	zero, _ := shareddomain.NewMoney(0, amount.Currency())
	if !amount.IsGreaterThan(zero) {
		return errors.New("deposit amount must be positive")
	}

	event := NewMoneyDepositedEvent(a.ID(), amount, a.Version()+1)
	a.Apply(event)
	a.RaiseEvent(event)

	return nil
}

// Withdraw は出金を行う
func (a *Account) Withdraw(amount shareddomain.Money) error {
	if a.status != AccountStatusActive {
		return errors.New("account is not active")
	}

	if amount.Currency() != a.balance.Currency() {
		return errors.New("currency mismatch")
	}

	zero, _ := shareddomain.NewMoney(0, amount.Currency())
	if !amount.IsGreaterThan(zero) {
		return errors.New("withdrawal amount must be positive")
	}

	if !a.balance.IsGreaterThanOrEqual(amount) {
		return errors.New("insufficient balance")
	}

	event := NewMoneyWithdrawnEvent(a.ID(), amount, a.Version()+1)
	a.Apply(event)
	a.RaiseEvent(event)

	return nil
}

// Close は口座を閉鎖する
func (a *Account) Close() error {
	if a.status == AccountStatusClosed {
		return errors.New("account is already closed")
	}

	zero, _ := shareddomain.NewMoney(0, a.balance.Currency())
	if !a.balance.Equals(zero) {
		return errors.New("cannot close account with non-zero balance")
	}

	event := NewAccountClosedEvent(a.ID(), a.Version()+1)
	a.Apply(event)
	a.RaiseEvent(event)

	return nil
}

// Getters
func (a *Account) OwnerName() string {
	return a.ownerName
}

func (a *Account) Balance() shareddomain.Money {
	return a.balance
}

func (a *Account) Status() AccountStatus {
	return a.status
}
