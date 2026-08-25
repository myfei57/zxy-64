package bms

import (
	"errors"
	"testing"

	"batterystore/internal/balance"
)

// 充电启动前必须确认均衡完成；均衡未完成时应拒绝充电，
// 避免低电压电芯未补平、中段压差越限导致整簇跳停。
func TestStartChargeRejectedBeforeBalanceDone(t *testing.T) {
	b := New()
	bal := balance.New() // done == false

	err := b.StartCharge(bal)
	if !errors.Is(err, ErrBalanceNotDone) {
		t.Fatalf("均衡未完成时应返回 ErrBalanceNotDone，得到: %v", err)
	}
}

func TestStartChargeAllowedAfterBalanceDone(t *testing.T) {
	b := New()
	bal := balance.New()
	bal.Run() // done == true

	if err := b.StartCharge(bal); err != nil {
		t.Fatalf("均衡完成后应允许充电，得到: %v", err)
	}
}

func TestStartChargeRejectedWithNilBalance(t *testing.T) {
	b := New()

	if err := b.StartCharge(nil); !errors.Is(err, ErrBalanceNotDone) {
		t.Fatalf("均衡对象缺失时应返回 ErrBalanceNotDone，得到: %v", err)
	}
}
