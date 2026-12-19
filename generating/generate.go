package generating

import "github.com/mazezen/bitcoin-go/core"

// GenerateToAddress
// https://developer.bitcoin.org/reference/rpc/generatetoaddress.html
// nblocks 立即生成多少个区块
// address 接收新生成的比特币的地址
// maxtries 需要尝试多少次迭代 默认 1000000
func GenerateToAddress(nblocks int, address string) ([]string, error) {
	args := []interface{}{nblocks, address}
	var reply []string
	if err := core.Call("generatetoaddress", args, &reply); err != nil {
		return nil, err
	}
	return reply, nil
}
