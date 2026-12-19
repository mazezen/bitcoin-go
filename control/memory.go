package control

import (
	"github.com/mazezen/bitcoin-go/core"
	"github.com/mazezen/bitcoin-go/respond"
)

// GetMemoryInfo
// https://developer.bitcoin.org/reference/rpc/getmemoryinfo.html
func GetMemoryInfo(mode string) (*respond.MemoryInfoResult, error) {
	if mode == "" {
		mode = "stats"
	}
	args := []interface{}{mode}
	var reply respond.MemoryInfoResult
	if err := core.Call("getmemoryinfo", args, &reply); err != nil {
		return nil, err
	}
	return &reply, nil
}
