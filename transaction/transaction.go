package transaction

import (
	"fmt"
	"log"
	"strings"

	"github.com/mazezen/bitcoin-go/core"
	"github.com/mazezen/bitcoin-go/respond"

	"github.com/shopspring/decimal"
)

// DecoderRawTransaction
// https://developer.bitcoin.org/reference/rpc/decoderawtransaction.html
func DecoderRawTransaction(txHex string, iswitness bool) (*respond.DecoderRawTransactionResult, error) {
	args := []interface{}{txHex, iswitness}
	var reply respond.DecoderRawTransactionResult
	if err := core.Call("decoderawtransaction", args, &reply); err != nil {
		return nil, err
	}
	return &reply, nil
}

// GetRawTransaction
// https://developer.bitcoin.org/reference/rpc/getrawtransaction.html
func GetRawTransaction(txid string, verbose bool, blockHash ...string) (*respond.RawTransactionResult, error) {
	args := []interface{}{txid, verbose}
	if len(blockHash) > 0 && blockHash[0] != "" {
		args = append(args, blockHash[0])
	}
	var reply respond.RawTransactionResult
	if err := core.Call("getrawtransaction", args, &reply); err != nil {
		return nil, err
	}
	return &reply, nil
}

// TxTransferSummary 解析后的交易汇总结构
type TxTransferSummary struct {
	Txid          string
	Confirmations uint64
	IsCoinbase    bool
	Inputs        []AddressAmount // 转出方列表（花费的 UTXO）
	Outputs       []AddressAmount // 转入方列表（新生成的 UTXO）
	Fee           decimal.Decimal // 矿工费（BTC）
}

type AddressAmount struct {
	Address string
	Amount  decimal.Decimal
}

func ParseTransaction(txid string) (*TxTransferSummary, error) {
	// 1. 查询交易详情
	tx, err := GetRawTransaction(txid, true)
	if err != nil {
		return nil, fmt.Errorf("查询交易 %s 失败: %w", txid, err)
	}

	summary := &TxTransferSummary{
		Txid:          tx.Txid,
		Confirmations: tx.Confirmations,
	}

	totalIn := decimal.Zero
	totalOut := decimal.Zero

	// 2. 解析转出方（遍历 Vin，反查上一笔交易的 Vout）
	// 判断是否为挖矿奖励交易（Coinbase 没有转出方地址）
	for _, vin := range tx.Vin {
		if vin.Coinbase != "" {
			summary.IsCoinbase = true
			continue
		}

		prevTx, err := GetRawTransaction(vin.Txid, true)
		if err != nil {
			log.Printf("反查前置交易 %s 失败: %v", vin.Txid, err)
			continue
		}

		if int(vin.Vout) < len(prevTx.Vout) {
			prevOut := prevTx.Vout[vin.Vout]
			totalIn = totalIn.Add(prevOut.Value)

			addrs := prevOut.ScriptPubKey.ExtractAddresses()
			addrStr := "未知/非标准脚本"
			if len(addrs) > 0 {
				addrStr = strings.Join(addrs, ",")
			}

			summary.Inputs = append(summary.Inputs, AddressAmount{
				Address: addrStr,
				Amount:  prevOut.Value,
			})
		}
	}

	// 3. 解析转入方（直接读取当前交易的 Vout）
	for _, vout := range tx.Vout {
		totalOut = totalOut.Add(vout.Value)

		// 跳过 OP_RETURN 等无金额的数据载体输出
		if vout.ScriptPubKey.Type == "nulldata" {
			continue
		}

		addrs := vout.ScriptPubKey.ExtractAddresses()
		addrStr := "未知/非标准脚本"
		if len(addrs) > 0 {
			addrStr = strings.Join(addrs, ",")
		}

		summary.Outputs = append(summary.Outputs, AddressAmount{
			Address: addrStr,
			Amount:  vout.Value,
		})
	}

	// 4. 计算矿工费（非 Coinbase 交易：总输入 - 总输出 = 手续费）
	if !summary.IsCoinbase && totalIn.GreaterThanOrEqual(totalOut) {
		summary.Fee = totalIn.Sub(totalOut)
	}

	return summary, nil
}
