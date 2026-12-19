package monitor

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/go-zeromq/zmq4"
	"github.com/mazezen/bitcoin-go/blockchain"
	"github.com/mazezen/bitcoin-go/generating"
	"github.com/mazezen/bitcoin-go/transaction"
	"github.com/mazezen/bitcoin-go/wallet"

	"github.com/shopspring/decimal"
)

// go:generate go test -v -run TestEndToEndTxMonitor
// TestEndToEndTxMonitor 端到端全自动测试：
// 后台实时监听 ZMQ (未确认交易 + 已确认区块) -> 前台自动发交易并挖块确认
func TestEndToEndTxMonitor(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 用于同步信号，确保测试等到捕获了“未确认”和“已确认”事件后再结束
	unconfirmedCaught := make(chan string, 10)
	confirmedCaught := make(chan string, 10)

	// =========================================================================
	// 第一部分：启动后台协程实时监听 ZMQ
	// =========================================================================

	// 1. 协程 A：监听未确认交易 (Mempool)
	go func() {
		sub := zmq4.NewSub(ctx)
		defer sub.Close()

		if err := sub.Dial("tcp://127.0.0.1:28332"); err != nil {
			t.Logf("[ZMQ-Tx] 连接失败: %v", err)
			return
		}
		if err := sub.SetOption(zmq4.OptionSubscribe, "hashtx"); err != nil {
			t.Logf("[ZMQ-Tx] 订阅失败: %v", err)
			return
		}
		fmt.Println("📡 [监听器已就绪] 正在监听未确认交易 (tcp://127.0.0.1:28332)...")

		for {
			msg, err := sub.Recv()
			if err != nil {
				return // ctx 取消时正常退出
			}
			if len(msg.Frames) >= 2 {
				txid := hex.EncodeToString(msg.Frames[1])
				fmt.Printf("\n⚡ [捕获未确认交易] TxID: %s\n", txid)
				printTxDetail(txid)

				select {
				case unconfirmedCaught <- txid:
				default:
				}
			}
		}
	}()

	// 2. 协程 B：监听已确认区块 (New Block)
	go func() {
		sub := zmq4.NewSub(ctx)
		defer sub.Close()

		if err := sub.Dial("tcp://127.0.0.1:28333"); err != nil {
			t.Logf("[ZMQ-Block] 连接失败: %v", err)
			return
		}
		if err := sub.SetOption(zmq4.OptionSubscribe, "hashblock"); err != nil {
			t.Logf("[ZMQ-Block] 订阅失败: %v", err)
			return
		}
		fmt.Println("📡 [监听器已就绪] 正在监听已确认区块 (tcp://127.0.0.1:28333)...")

		for {
			msg, err := sub.Recv()
			if err != nil {
				return
			}
			if len(msg.Frames) >= 2 {
				blockHash := hex.EncodeToString(msg.Frames[1])
				fmt.Printf("\n✅ [捕获已确认新区块] BlockHash: %s\n", blockHash)
				printBlockDetail(blockHash)

				select {
				case confirmedCaught <- blockHash:
				default:
				}
			}
		}
	}()

	// 等待 1 秒确保 ZMQ 订阅握手完成（避免漏掉最开始发出的消息）
	time.Sleep(1 * time.Second)

	// =========================================================================
	// 第二部分：前台执行钱包初始化、出块成熟、发交易、挖块确认
	// =========================================================================

	// 步骤 1：幂等创建或加载钱包
	walletName := "testwallet"
	if _, err := wallet.CreateWallet(walletName, false, false, "", false, true); err != nil {
		// 注意：这里确保你的 LoadWallet 只传一个参数 ["testwallet"]
		if _, loadErr := wallet.LoadWallet(walletName, nil); loadErr != nil && !strings.Contains(loadErr.Error(), "is already loaded") {
			t.Fatalf("创建或加载钱包失败: createErr=%v, loadErr=%v", err, loadErr)
		}
		fmt.Printf("\n👛 钱包 [%s] 已加载\n", walletName)
	} else {
		fmt.Printf("\n👛 钱包 [%s] 创建成功\n", walletName)
	}

	// 步骤 2：生成矿工奖励地址，并确保链高度 >= 101 使奖励成熟
	minerAddr, err := wallet.GetNewAddress("", "")
	if err != nil {
		t.Fatalf("生成矿工地址失败: %v", err)
	}

	blockCount, err := blockchain.GetBlockCount()
	if err != nil {
		t.Fatalf("获取区块高度失败: %v", err)
	}
	if blockCount < 101 {
		needBlocks := int(101 - blockCount)
		fmt.Printf("⛏️ 当前高度 %d，正在挖 %d 个区块使奖励成熟...\n", blockCount, needBlocks)
		if _, err := generating.GenerateToAddress(needBlocks, minerAddr); err != nil {
			t.Fatalf("挖初始区块失败: %v", err)
		}
		// 稍微等一下让初始区块的 ZMQ 日志刷完
		time.Sleep(500 * time.Millisecond)
	}

	// 步骤 3：生成接收地址并发送一笔 1.5 BTC 测试交易
	receiverAddr, err := wallet.GetNewAddress("", "")
	if err != nil {
		t.Fatalf("生成接收地址失败: %v", err)
	}
	fmt.Printf("\n🚀 准备向地址 %s 转账 1.5 BTC...\n", receiverAddr)

	targetTxid, err := wallet.SendToAddress(receiverAddr, "1.5")
	if err != nil {
		t.Fatalf("发送交易失败: %v", err)
	}
	fmt.Printf("📤 交易已广播! TxID: %s\n", targetTxid)

	// 等待 ZMQ 捕获到这笔“未确认交易”
	waitForEvent(t, unconfirmedCaught, targetTxid, 5*time.Second, "未确认交易")

	// 步骤 4：手动挖 1 个区块，将该交易打包确认
	fmt.Println("\n⛏️ 正在挖 1 个新区块以确认交易...")
	newBlocks, err := generating.GenerateToAddress(1, minerAddr)
	if err != nil {
		t.Fatalf("挖确认区块失败: %v", err)
	}
	targetBlockHash := newBlocks[0]

	// 等待 ZMQ 捕获到这个“已确认新区块”
	waitForEvent(t, confirmedCaught, targetBlockHash, 5*time.Second, "已确认新区块")

	// 留出 500ms 让控制台打印完所有详情再退出测试
	time.Sleep(500 * time.Millisecond)
	fmt.Println("\n🎉 端到端全自动监听测试全部通过！")
}

// waitForEvent 等待指定事件被 ZMQ 监听器捕获（带超时保护）
func waitForEvent(t *testing.T, ch <-chan string, expectedID string, timeout time.Duration, eventName string) {
	deadline := time.After(timeout)
	for {
		select {
		case gotID := <-ch:
			if gotID == expectedID {
				return
			}
		case <-deadline:
			t.Fatalf("超时：在 %v 内未通过 ZMQ 捕获到%s (%s)", timeout, eventName, expectedID)
		}
	}
}

// printTxDetail 查询并打印单笔交易的转出、转入和矿工费
func printTxDetail(txid string) {
	// 调用你封装的 GetRawTransaction(txid, true)
	tx, err := transaction.GetRawTransaction(txid, true)
	if err != nil {
		fmt.Printf("   [解析失败] %v\n", err)
		return
	}

	totalIn := decimal.Zero
	totalOut := decimal.Zero
	isCoinbase := false

	fmt.Println("   [转出方 From]:")
	for _, vin := range tx.Vin {
		if vin.Coinbase != "" {
			isCoinbase = true
			fmt.Println("     -> Coinbase (系统挖矿奖励)")
			continue
		}
		prevTx, err := transaction.GetRawTransaction(vin.Txid, true)
		if err == nil && int(vin.Vout) < len(prevTx.Vout) {
			prevOut := prevTx.Vout[vin.Vout]
			totalIn = totalIn.Add(prevOut.Value)
			fmt.Printf("     -> 地址: %v | 金额: %s BTC\n", prevOut.ScriptPubKey.ExtractAddresses(), prevOut.Value.StringFixed(8))
		}
	}

	fmt.Println("   [转入方 To]:")
	for _, vout := range tx.Vout {
		totalOut = totalOut.Add(vout.Value)
		if vout.ScriptPubKey.Type == "nulldata" {
			continue
		}
		fmt.Printf("     -> 地址: %v | 金额: %s BTC\n", vout.ScriptPubKey.ExtractAddresses(), vout.Value.StringFixed(8))
	}

	if !isCoinbase {
		fmt.Printf("   [矿工费 Fee]: %s BTC\n", totalIn.Sub(totalOut).StringFixed(8))
	}
}

// printBlockDetail 查询并打印区块内所有已确认交易
func printBlockDetail(blockHash string) {
	// 调用你封装的 GetBlockVerbose2(blockHash, 2)
	block, err := blockchain.GetBlockVerbose2(blockHash, 2)
	if err != nil {
		fmt.Printf("   [解析区块失败] %v\n", err)
		return
	}
	fmt.Printf("   区块高度: %d | 交易总数: %d\n", block.Height, len(block.Tx))
	for i, tx := range block.Tx {
		fmt.Printf("   --- 区块内交易 [%d/%d] TxID: %s ---\n", i+1, len(block.Tx), tx.Txid)
		printTxDetail(tx.Txid)
	}
}
