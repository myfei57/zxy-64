package bms

import (
	"errors"

	"batterystore/internal/balance"
)

var ErrBalanceNotDone = errors.New("balancing not finished")

func (b *BMS) StartCharge(bal *balance.Balance) error {
	if bal == nil || !bal.Done() {
		return ErrBalanceNotDone
	}
	return nil
}
