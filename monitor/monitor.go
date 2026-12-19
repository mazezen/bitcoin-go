package monitor

import (
	"context"
	"encoding/hex"
	"fmt"
	"log"
	"strings"

	"github.com/go-zeromq/zmq4"
	"github.com/mazezen/bitcoin-go/blockchain"
	"github.com/mazezen/bitcoin-go/transaction"

	"github.com/shopspring/decimal"
)

// 1. 监听未确认交易（交易刚进入内存池 Mempool 时触发）
func WatchUnconfirmedTx(ctx context.Context) {
	sub := zmq4.NewSub(ctx)
	defer sub.Close()

	if err := sub.Dial("tcp://127.0.0.1:28332"); err != nil {
		log.Fatalf("连接 ZMQ hashtx 失败: %v", err)
	}
	// 订阅 "hashtx" 主题
	if err := sub.SetOption(zmq4.OptionSubscribe, "hashtx"); err != nil {
		log.Fatalf("订阅 hashtx 失败: %v", err)
	}

	fmt.Println("开始监听未确认交易 (Mempool)...")
	for {
		msg, err := sub.Recv()
		if err != nil {
			log.Printf("接收未确认交易异常: %v", err)
			return
		}
		// msg.Frames[0] 是主题 "hashtx"
		// msg.Frames[1] 是 32 字节的 txid（大端序，直接转 hex 即可）
		if len(msg.Frames) >= 2 {
			txid := hex.EncodeToString(msg.Frames[1])
			fmt.Printf("\n[未确认交易] 捕获新交易: txid=%s\n", txid)

			summary, err := transaction.ParseTransaction(txid)
			if err != nil {
				log.Printf("解析交易失败: %v", err)
				continue
			}

			// 根据确认数区分未确认与已打包交易
			if summary.Confirmations == 0 {
				fmt.Printf("\n⚡ [未确认交易 - Mempool] TxID: %s\n", txid)
			} else {
				fmt.Printf("\n📦 [已打包交易 - 确认数: %d] TxID: %s (跳过重复处理)\n", summary.Confirmations, txid)
				continue // 如果已确认交易由 hashblock 负责，这里直接 continue 即可
			}

			fmt.Println("  --- 转出 (From) ---")
			for _, in := range summary.Inputs {
				fmt.Printf("  地址: %s | 金额: %s BTC\n", in.Address, in.Amount.StringFixed(8))
			}

			fmt.Println("  --- 转入 (To) ---")
			for _, out := range summary.Outputs {
				fmt.Printf("  地址: %s | 金额: %s BTC\n", out.Address, out.Amount.StringFixed(8))
			}
			fmt.Printf("  --- 矿工费: %s BTC ---\n", summary.Fee.StringFixed(8))
		}
	}
}

// 2. 监听已确认交易（新区块打包上链时触发）
func WatchConfirmedTx(ctx context.Context) {
	sub := zmq4.NewSub(ctx)
	defer sub.Close()

	if err := sub.Dial("tcp://127.0.0.1:28333"); err != nil {
		log.Fatalf("连接 ZMQ hashblock 失败: %v", err)
	}
	// 订阅 "hashblock" 主题
	if err := sub.SetOption(zmq4.OptionSubscribe, "hashblock"); err != nil {
		log.Fatalf("订阅 hashblock 失败: %v", err)
	}

	fmt.Println("开始监听已确认交易 (新区块)...")
	for {
		msg, err := sub.Recv()
		if err != nil {
			log.Printf("接收新区块异常: %v", err)
			return
		}
		// msg.Frames[1] 是 32 字节的新区块哈希
		if len(msg.Frames) >= 2 {
			blockHash := hex.EncodeToString(msg.Frames[1])
			fmt.Printf("\n==================== [新区块上链] ====================\n")
			fmt.Printf("区块哈希: %s\n", blockHash)

			// 1. 获取区块及内部所有交易详情 (verbosity = 2)
			block, err := blockchain.GetBlockVerbose2(blockHash, 2)
			if err != nil {
				log.Printf("获取区块 %s 详情失败: %v\n", blockHash, err)
				continue
			}
			fmt.Printf("区块高度: %d | 包含交易数: %d\n", block.Height, len(block.Tx))

			// 2. 遍历区块内的每一笔已确认交易
			for idx, tx := range block.Tx {
				fmt.Printf("\n--- 交易 [%d/%d] TxID: %s ---\n", idx+1, len(block.Tx), tx.Txid)

				totalIn := decimal.Zero
				totalOut := decimal.Zero
				isCoinbase := false

				// 3. 解析转出方 (Vin)
				fmt.Println("  [转出方 From]:")
				for _, vin := range tx.Vin {
					// 判断是否为挖矿奖励交易（区块第 0 笔固定为 Coinbase）
					if vin.Coinbase != "" {
						isCoinbase = true
						fmt.Println("    -> Coinbase (系统挖矿奖励，无转出方)")
						continue
					}

					// verbosity=2 需反查前置交易获取转出地址和金额
					prevTx, err := transaction.GetRawTransaction(vin.Txid, true)
					if err != nil {
						log.Printf("    -> 反查前置交易 %s 失败: %v\n", vin.Txid, err)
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
						fmt.Printf("    -> 地址: %s | 金额: %s BTC\n", addrStr, prevOut.Value.StringFixed(8))
					}
				}

				// 4. 解析转入方 (Vout)
				fmt.Println("  [转入方 To]:")
				for _, vout := range tx.Vout {
					totalOut = totalOut.Add(vout.Value)

					// 跳过 OP_RETURN 等无金额的数据输出
					if vout.ScriptPubKey.Type == "nulldata" {
						continue
					}

					addrs := vout.ScriptPubKey.ExtractAddresses()
					addrStr := "未知/非标准脚本"
					if len(addrs) > 0 {
						addrStr = strings.Join(addrs, ",")
					}
					fmt.Printf("    -> 地址: %s | 金额: %s BTC\n", addrStr, vout.Value.StringFixed(8))
				}

				// 5. 计算并打印矿工费
				if isCoinbase {
					fmt.Printf("  [矿工费 Fee]: 0.00000000 BTC (区块总奖励+手续费收入: %s BTC)\n", totalOut.StringFixed(8))
				} else {
					fee := totalIn.Sub(totalOut)
					if fee.IsNegative() {
						fee = decimal.Zero
					}
					fmt.Printf("  [矿工费 Fee]: %s BTC\n", fee.StringFixed(8))
				}
			}
			fmt.Printf("======================================================\n")
		}
	}
}
