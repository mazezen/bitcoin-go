package transfer

import (
	"fmt"
	"strings"
	"testing"

	"github.com/mazezen/bitcoin-go/blockchain"
	"github.com/mazezen/bitcoin-go/generating"
	"github.com/mazezen/bitcoin-go/transaction"
	"github.com/mazezen/bitcoin-go/wallet"

	"github.com/shopspring/decimal"
)

func roundBTC(val decimal.Decimal) decimal.Decimal {
	return val.Round(8)
}

// TestRawTransactionFullFlow 完整演示：选币 -> 构建原始交易 -> 签名 -> 广播 -> 挖块确认
// go:generate go test -v -run TestRawTransactionFullFlow
func TestRawTransactionFullFlow(t *testing.T) {
	// 1. 准备钱包
	wName := "testwallet"
	if _, err := wallet.CreateWallet(wName, false, false, "", false, true); err != nil {
		if _, lErr := wallet.LoadWallet(wName, nil); lErr != nil && !strings.Contains(lErr.Error(), "is already loaded") {
			t.Fatalf("钱包初始化失败: %v / %v", err, lErr)
		}
	}

	// 2. 确保有足够成熟区块
	minerAddr, err := wallet.GetNewAddress("", "")
	if err != nil {
		t.Fatalf("生成矿工地址失败: %v", err)
	}
	height, _ := blockchain.GetBlockCount()
	if height < 101 {
		if _, err := generating.GenerateToAddress(int(101-height), minerAddr); err != nil {
			t.Fatalf("补挖初始区块失败: %v", err)
		}
	}

	utxos, err := ListunSpent(0, 9999999)
	if err != nil {
		t.Fatalf("获取 UTXO 失败: %v", err)
	}

	var picked *utxoItem
	sendAmount := decimal.NewFromFloat(2.0)
	feeAmount := decimal.NewFromFloat(0.0001)
	for i := range utxos {
		if utxos[i].Spendable && utxos[i].Amount.GreaterThanOrEqual(sendAmount.Add(feeAmount)) {
			picked = utxos[i]
			break
		}
	}
	if picked == nil {
		t.Fatalf("未找到满足 %s BTC 的可用 UTXO", sendAmount.Add(feeAmount).StringFixed(4))
	}
	fmt.Printf("1. [选币成功] TxID=%s, Vout=%d, 金额=%s BTC\n", picked.Txid, picked.Vout, picked.Amount.StringFixed(8))

	// 4. 构建原始交易 (createrawtransaction)
	toAddr, _ := wallet.GetNewAddress("", "")
	changeAddr, _ := wallet.GetNewAddress("", "")
	changeAmount := roundBTC(picked.Amount.Sub(sendAmount).Sub(feeAmount))

	inputs := []TxInput{
		{
			Txid: picked.Txid,
			Vout: picked.Vout,
		},
	}
	outputs := map[string]decimal.Decimal{
		toAddr:     sendAmount,
		changeAddr: changeAmount,
	}
	unsignedHex, err := CreateRawTransaction(inputs, outputs)
	if err != nil {
		t.Fatalf("构建原始交易失败: %v", err)
	}
	fmt.Printf("2. [构建未签名交易] Hex长度=%d\n", len(unsignedHex))

	// 5. 钱包私钥签名 (signrawtransactionwithwallet)
	signed, err := SignRawTransactionWithWallet(unsignedHex)
	if err != nil || !signed.Complete {
		t.Fatalf("交易签名失败: err=%v, complete=%v", err, signed.Complete)
	}

	fmt.Printf("3. [签名完成] Complete=%v\n", signed.Complete)

	// 6. 广播交易上链 (sendrawtransaction)
	broadcastedTxid, err := SendRawTransaction(signed.Hex)
	if err != nil {
		t.Fatalf("广播交易失败: %v", err)
	}
	fmt.Printf("4. [广播成功] TxID=%s (已进入内存池)\n", broadcastedTxid)

	// 7. 挖 1 个新区块确认并验证
	blocks, err := generating.GenerateToAddress(1, minerAddr)
	if err != nil {
		t.Fatalf("挖块确认失败: %v", err)
	}
	txDetail, err := transaction.GetRawTransaction(broadcastedTxid, true)
	if err != nil {
		t.Fatalf("查询已确认交易失败: %v", err)
	}
	fmt.Printf("5. [上链确认] 区块哈希=%s, 确认数=%d\n", blocks[0], txDetail.Confirmations)
}
