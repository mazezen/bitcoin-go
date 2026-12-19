package blockchain

import (
	"github.com/mazezen/bitcoin-go/core"
	"github.com/shopspring/decimal"
)

// GetBalance
// https://developer.bitcoin.org/reference/rpc/getbalance.html
func GetBalance() (decimal.Decimal, error) {
	var reply decimal.Decimal
	if err := core.Call("getbalance", nil, &reply); err != nil {
		return decimal.Zero, nil
	}
	return reply, nil
}
