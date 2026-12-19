package blockchain

import "github.com/mazezen/bitcoin-go/core"

// GetBalance
// https://developer.bitcoin.org/reference/rpc/getbalance.html
func GetBalance() (float64, error) {
	var reply float64
	if err := core.Call("getbalance", nil, &reply); err != nil {
		return 0, nil
	}
	return reply, nil
}
