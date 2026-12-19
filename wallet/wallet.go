package wallet

import (
	"github.com/mazezen/bitcoin-go/core"
	"github.com/mazezen/bitcoin-go/respond"
)

// https://developer.bitcoin.org/reference/rpc/createwallet.html
// walletName 新钱包的名称. 如果这是一个路径, 则钱包将创建在该路径位置
// disablePrivateKeys 禁用私钥功能(在此模式下仅支持只读权限). 默认为 false
// blank 创建空白钱包. 空白钱包没有密钥或 HD 种子。可以使用 sethdseed 命令设置密钥或 HD 种子 默认为 false
// passphrase 使用此密码短语加密钱包
// avoidReuse 记录硬币的重复使用情况，并考虑到隐私因素，区别对待脏硬币和干净硬币 默认为 false
// descriptors 创建一个原生描述符钱包。该钱包内部将使用描述符来处理地址创建 默认为 false
func CreateWallet(
	walletName string,
	disablePrivateKeys bool,
	blank bool,
	passphrase string,
	avoidReuse bool,
	descriptors bool,
) (*respond.CreateWalletResult, error) {
	args := []interface{}{
		walletName,
		disablePrivateKeys,
		blank,
		passphrase,
		avoidReuse,
		descriptors,
	}
	var reply respond.CreateWalletResult
	if err := core.Call("createwallet", args, &reply); err != nil {
		return nil, err
	}
	return &reply, nil
}

// LoadWallet 加载本地已有的钱包
// loadOnStartup: 是否在下次启动 bitcoind 时自动加载（传 nil 使用默认行为）
func LoadWallet(filename string, loadOnStartup *bool) (*respond.CreateWalletResult, error) {
	args := []interface{}{filename}
	if loadOnStartup != nil {
		args = append(args, *loadOnStartup)
	}
	var reply respond.CreateWalletResult
	if err := core.Call("loadwallet", args, &reply); err != nil {
		return nil, err
	}
	return &reply, nil
}
