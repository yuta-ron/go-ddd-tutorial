package presentation

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/yuta-ron/ddd-tutorial/account/application"
)

// AccountHTTPHandler は口座のHTTPハンドラ
type AccountHTTPHandler struct {
	commandHandler *application.AccountCommandHandler
	queryService   application.AccountQueryService
}

func NewAccountHTTPHandler(
	commandHandler *application.AccountCommandHandler,
	queryService application.AccountQueryService,
) *AccountHTTPHandler {
	return &AccountHTTPHandler{
		commandHandler: commandHandler,
		queryService:   queryService,
	}
}

// RegisterRoutes はルートを登録する
func (h *AccountHTTPHandler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/accounts", h.OpenAccount).Methods("POST")
	router.HandleFunc("/accounts/{id}", h.GetAccount).Methods("GET")
	router.HandleFunc("/accounts", h.ListAccounts).Methods("GET")
	router.HandleFunc("/accounts/{id}/deposit", h.Deposit).Methods("POST")
	router.HandleFunc("/accounts/{id}/withdraw", h.Withdraw).Methods("POST")
	router.HandleFunc("/accounts/{id}/close", h.Close).Methods("POST")
}

// OpenAccountRequest は口座開設リクエスト
type OpenAccountRequest struct {
	OwnerName     string `json:"owner_name"`
	InitialAmount int64  `json:"initial_amount"`
	Currency      string `json:"currency"`
}

// OpenAccountResponse は口座開設レスポンス
type OpenAccountResponse struct {
	AccountID string `json:"account_id"`
}

// OpenAccount は口座を開設する
func (h *AccountHTTPHandler) OpenAccount(w http.ResponseWriter, r *http.Request) {
	var req OpenAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	cmd := application.OpenAccountCommand{
		OwnerName:     req.OwnerName,
		InitialAmount: req.InitialAmount,
		Currency:      req.Currency,
	}

	accountID, err := h.commandHandler.HandleOpenAccount(r.Context(), cmd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp := OpenAccountResponse{AccountID: accountID}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(resp)
}

// GetAccount は口座情報を取得する
func (h *AccountHTTPHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["id"]

	account, err := h.queryService.FindByID(r.Context(), accountID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if account == nil {
		http.Error(w, "account not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(account)
}

// ListAccounts は全口座を取得する
func (h *AccountHTTPHandler) ListAccounts(w http.ResponseWriter, r *http.Request) {
	accounts, err := h.queryService.FindAll(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(accounts)
}

// DepositRequest は入金リクエスト
type DepositRequest struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

// Deposit は入金する
func (h *AccountHTTPHandler) Deposit(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["id"]

	var req DepositRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	cmd := application.DepositMoneyCommand{
		AccountID: accountID,
		Amount:    req.Amount,
		Currency:  req.Currency,
	}

	if err := h.commandHandler.HandleDepositMoney(r.Context(), cmd); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// WithdrawRequest は出金リクエスト
type WithdrawRequest struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

// Withdraw は出金する
func (h *AccountHTTPHandler) Withdraw(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["id"]

	var req WithdrawRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	cmd := application.WithdrawMoneyCommand{
		AccountID: accountID,
		Amount:    req.Amount,
		Currency:  req.Currency,
	}

	if err := h.commandHandler.HandleWithdrawMoney(r.Context(), cmd); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}

// Close は口座を閉鎖する
func (h *AccountHTTPHandler) Close(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	accountID := vars["id"]

	cmd := application.CloseAccountCommand{
		AccountID: accountID,
	}

	if err := h.commandHandler.HandleCloseAccount(r.Context(), cmd); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}
