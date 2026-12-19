package control

import (
	"github.com/mazezen/bitcoin-go/core"
	"github.com/mazezen/bitcoin-go/respond"
)

// GetRpcInfo
// https://developer.bitcoin.org/reference/rpc/getrpcinfo.html
func GetRpcInfo() (*respond.RpcInfoResult, error) {
	var reply respond.RpcInfoResult
	if err := core.Call("getrpcinfo", nil, &reply); err != nil {
		return nil, err
	}
	return &reply, nil
}
