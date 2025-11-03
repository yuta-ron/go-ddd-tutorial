package infrastructure

import (
	"encoding/json"
	"errors"

	"github.com/yuta-ron/ddd-tutorial/account/domain"
	shareddomain "github.com/yuta-ron/ddd-tutorial/shared/domain"
)

// AccountEventSerializer は口座イベントのシリアライザ
type AccountEventSerializer struct{}

func NewAccountEventSerializer() *AccountEventSerializer {
	return &AccountEventSerializer{}
}

// Serialize はイベントをJSONにシリアライズする
func (s *AccountEventSerializer) Serialize(event shareddomain.DomainEvent) ([]byte, error) {
	return json.Marshal(event)
}

// Deserialize はJSONからイベントをデシリアライズする
func (s *AccountEventSerializer) Deserialize(eventType string, data []byte) (shareddomain.DomainEvent, error) {
	switch eventType {
	case domain.EventTypeAccountOpened:
		var event domain.AccountOpenedEvent
		if err := json.Unmarshal(data, &event); err != nil {
			return nil, err
		}
		return &event, nil

	case domain.EventTypeMoneyDeposited:
		var event domain.MoneyDepositedEvent
		if err := json.Unmarshal(data, &event); err != nil {
			return nil, err
		}
		return &event, nil

	case domain.EventTypeMoneyWithdrawn:
		var event domain.MoneyWithdrawnEvent
		if err := json.Unmarshal(data, &event); err != nil {
			return nil, err
		}
		return &event, nil

	case domain.EventTypeAccountClosed:
		var event domain.AccountClosedEvent
		if err := json.Unmarshal(data, &event); err != nil {
			return nil, err
		}
		return &event, nil

	default:
		return nil, errors.New("unknown event type: " + eventType)
	}
}
