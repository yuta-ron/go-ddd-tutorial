package application

import (
	"context"
	"errors"

	"github.com/yuta-ron/ddd-tutorial/account/domain"
	shareddomain "github.com/yuta-ron/ddd-tutorial/shared/domain"
)

// AccountCommandHandler は口座コマンドハンドラ
type AccountCommandHandler struct {
	repository domain.AccountRepository
}

func NewAccountCommandHandler(repository domain.AccountRepository) *AccountCommandHandler {
	return &AccountCommandHandler{
		repository: repository,
	}
}

// HandleOpenAccount は口座開設を処理する
func (h *AccountCommandHandler) HandleOpenAccount(ctx context.Context, cmd OpenAccountCommand) (string, error) {
	// 値オブジェクトの作成
	initialDeposit, err := shareddomain.NewMoney(cmd.InitialAmount, cmd.Currency)
	if err != nil {
		return "", err
	}

	// 集約の作成
	account, err := domain.NewAccount(cmd.OwnerName, initialDeposit)
	if err != nil {
		return "", err
	}

	// 永続化
	if err := h.repository.Save(ctx, account); err != nil {
		return "", err
	}

	return account.ID(), nil
}

// HandleDepositMoney は入金を処理する
func (h *AccountCommandHandler) HandleDepositMoney(ctx context.Context, cmd DepositMoneyCommand) error {
	// 集約の取得
	account, err := h.repository.FindByID(ctx, cmd.AccountID)
	if err != nil {
		return err
	}
	if account == nil {
		return errors.New("account not found")
	}

	// 値オブジェクトの作成
	amount, err := shareddomain.NewMoney(cmd.Amount, cmd.Currency)
	if err != nil {
		return err
	}

	// ビジネスロジックの実行
	if err := account.Deposit(amount); err != nil {
		return err
	}

	// 永続化
	return h.repository.Save(ctx, account)
}

// HandleWithdrawMoney は出金を処理する
func (h *AccountCommandHandler) HandleWithdrawMoney(ctx context.Context, cmd WithdrawMoneyCommand) error {
	// 集約の取得
	account, err := h.repository.FindByID(ctx, cmd.AccountID)
	if err != nil {
		return err
	}
	if account == nil {
		return errors.New("account not found")
	}

	// 値オブジェクトの作成
	amount, err := shareddomain.NewMoney(cmd.Amount, cmd.Currency)
	if err != nil {
		return err
	}

	// ビジネスロジックの実行
	if err := account.Withdraw(amount); err != nil {
		return err
	}

	// 永続化
	return h.repository.Save(ctx, account)
}

// HandleCloseAccount は口座閉鎖を処理する
func (h *AccountCommandHandler) HandleCloseAccount(ctx context.Context, cmd CloseAccountCommand) error {
	// 集約の取得
	account, err := h.repository.FindByID(ctx, cmd.AccountID)
	if err != nil {
		return err
	}
	if account == nil {
		return errors.New("account not found")
	}

	// ビジネスロジックの実行
	if err := account.Close(); err != nil {
		return err
	}

	// 永続化
	return h.repository.Save(ctx, account)
}
