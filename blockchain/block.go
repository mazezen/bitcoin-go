package blockchain

import (
	"github.com/mazezen/bitcoin-go/core"
	"github.com/mazezen/bitcoin-go/respond"
)

// GetBestBlockHash
// https://developer.bitcoin.org/reference/rpc/getbestblockhash.html
func GetBestBlockHash() (string, error) {
	var blockHash string
	if err := core.Call("getbestblockhash", []interface{}{}, &blockHash); err != nil {
		return "", err
	}
	return blockHash, nil
}

// GetBlock
// https://developer.bitcoin.org/reference/rpc/getblock.html
func GetBlockVerbose0(blockHash string, verbosity int) (string, error) {
	args := []interface{}{blockHash, verbosity}
	var reply string
	if err := core.Call("getblock", args, &reply); err != nil {
		return "", err
	}
	return reply, nil
}

// GetBlock
// https://developer.bitcoin.org/reference/rpc/getblock.html
func GetBlockVerbose1(blockHash string, verbosity int) (*respond.GetBlockVerbose1TxResult, error) {
	args := []interface{}{blockHash, verbosity}
	var reply respond.GetBlockVerbose1TxResult
	if err := core.Call("getblock", args, &reply); err != nil {
		return nil, err
	}
	return &reply, nil
}

// GetBlock
// https://developer.bitcoin.org/reference/rpc/getblock.html
func GetBlockVerbose2(blockHash string, verbosity int) (*respond.GetBlockVerbose2TxResult, error) {
	args := []interface{}{blockHash, verbosity}
	var reply respond.GetBlockVerbose2TxResult
	if err := core.Call("getblock", args, &reply); err != nil {
		return nil, err
	}
	return &reply, nil
}

// GetBlockCount
// https://developer.bitcoin.org/reference/rpc/getblockcount.html
func GetBlockCount() (int64, error) {
	var reply int64
	if err := core.Call("getblockcount", nil, &reply); err != nil {
		return 0, nil
	}
	return reply, nil
}
