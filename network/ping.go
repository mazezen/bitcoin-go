package network

import "github.com/mazezen/bitcoin-go/core"

// Ping
// https://developer.bitcoin.org/reference/rpc/ping.html
func Ping() error {
	return core.Call("ping", nil, nil)
}
