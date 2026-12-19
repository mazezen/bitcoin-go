package wallet

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mazezen/bitcoin-go/blockchain"
	"github.com/mazezen/bitcoin-go/generating"
)

// go:generate go test -v -run TestCreateWallet
// 从零到一完成第一笔交易测试
// 1. 创建本地钱包
// 2. 生成一个接收奖励的地址
// 3. 挖出 101 个区块获得可用测试币
// 4. 查询余额,奖励是否到账
// 5. 生成一个接口交易的地址
// 6. 发送交易
// 7. 再挖一个区块把交易打包确认(在 regtest 下不会自动出块，必须手动触发）
//
// 成功响类如下:
// ➜ go test -v -run TestCreateWallet
// === RUN   TestCreateWallet
// =================================================
// 钱包 [testwallet] 加载成功
// =================================================
//
// =================================================
// 生成一个接收奖励的地址: bcrt1qmpracz05a92tvwu558lvq7awcv47pyg9tvpgyq
// =================================================
//
// =================================================
// 已存在 101 个存款无需再挖, 可用即可
// =================================================
//
// 查询余额成功: 49.99997180
// =================================================
//
// =================================================
// 生成一个接收交易的地址: bcrt1q9gkjgfu57myse5try7mnshxvmc3yzkkgn5qgm5
// =================================================
//
// =================================================
// 发送交易成功: 11f62db1fc01b2075db61c32c41a739b1d24a803c5ac934784cdca9ee1932468
// =================================================
//
// =================================================
// 挖块 hex: 1f811fb20ce761197de539905fed68d88d8e0db39f23de88a22ef2b4257b02c0
// =================================================
// --- PASS: TestCreateWallet (0.04s)
// PASS
// ok
func TestCreateWallet(t *testing.T) {
	// 1. 创建一个本地钱包
	fmt.Println("=================================================")
	walletName := "testwallet"
	_, err := CreateWallet(walletName, false, false, "", false, true)
	if err != nil {
		// 1.2 如果创建失败(如已创建),尝试自动加载
		_, loadErr := LoadWallet(walletName, nil)
		// 如果报错包含 "is already loaded"，说明节点重启后已经自动加载过了，直接忽略错误继续即可
		if loadErr != nil && !strings.Contains(loadErr.Error(), "is already loaded") {
			t.Fatalf("创建或加载钱包失败: createErr=%v, loadErr=%v\n", err, loadErr)
		}
		fmt.Printf("钱包 [%s] 加载成功\n", walletName)
	} else {
		fmt.Printf("钱包 [%s] 创建成功\n", walletName)
	}
	fmt.Println("=================================================")

	fmt.Println()
	// 2. 生成一个接收奖励的地址
	fmt.Println("=================================================")
	addr1, err := GetNewAddress("", "")
	if err != nil {
		t.Fatalf("生成一个接收奖励的地址失败: %v\n", err)
	}
	fmt.Printf("生成一个接收奖励的地址: %s\n", addr1)
	fmt.Println("=================================================")

	// 3. 挖出 101 个区块获得可用测试币
	fmt.Println()
	fmt.Println("=================================================")
	bc, err := blockchain.GetBlockCount()
	if err != nil {
		t.Fatalf("获取区块高度失败: %v", err)
	}
	if bc < 101 {
		ss, err := generating.GenerateToAddress(101, addr1)
		if err != nil {
			t.Fatalf("挖101个区块失败: %v\n", err)
		}
		for _, v := range ss {
			fmt.Printf("挖块 hex: %s\n", v)
		}
	}
	fmt.Println("已存在 101 个存款无需再挖, 可用即可")

	fmt.Println("=================================================")

	// 4. 查询余额,奖励是否到账
	fmt.Println()
	balance, err := blockchain.GetBalance()
	if err != nil {
		t.Fatalf("查询余额失败: %v\n", err)
	}
	fmt.Printf("查询余额成功: %s\n", balance.StringFixed(8))
	fmt.Println("=================================================")

	// 5. 生成一个接收交易的地址
	fmt.Println()
	fmt.Println("=================================================")
	addr2, err := GetNewAddress("", "")
	if err != nil {
		t.Fatalf("生成一个接收交易的地址失败: %v\n", err)
	}
	fmt.Printf("生成一个接收交易的地址: %s\n", addr2)
	fmt.Println("=================================================")

	// 6. 发送交易
	fmt.Println()
	fmt.Println("=================================================")
	txid, err := SendToAddress(addr2, "1.5")
	if err != nil {
		t.Fatalf("发送交易失败: %v\n", err)
	}
	fmt.Printf("发送交易成功: %s\n", txid)
	fmt.Println("=================================================")
	// 7. 再挖一个区块把交易打包确认(在 regtest 下不会自动出块，必须手动触发）
	fmt.Println()
	fmt.Println("=================================================")
	vv, err := generating.GenerateToAddress(1, addr1)
	if err != nil {
		t.Fatalf("挖块打包确认交易失败: %v\n", err)
	}
	for _, v := range vv {
		fmt.Printf("挖块 hex: %s\n", v)
	}
	fmt.Println("=================================================")
}
