package wallet

import (
	"github.com/mazezen/bitcoin-go/core"
)

// GetNewAddress
// https://developer.bitcoin.org/reference/rpc/getnewaddress.html
// addressType: 选项包括“legacy”、“p2sh-segwit”和“bech32
func GetNewAddress(label string, addressType string) (string, error) {
	args := []interface{}{}
	if label != "" {
		args = append(args, label)
	}
	if addressType != "" {
		args = append(args, addressType)
	}
	var reply string
	if err := core.Call("getnewaddress", args, &reply); err != nil {
		return "", nil
	}
	return reply, nil
}

// SendToAddress
// https://developer.bitcoin.org/reference/rpc/sendtoaddress.html
func SendToAddress(to string, amount string) (string, error) {
	args := []interface{}{to, amount}
	var reply string
	if err := core.Call("sendtoaddress", args, &reply); err != nil {
		return "", err
	}
	return reply, nil
}
