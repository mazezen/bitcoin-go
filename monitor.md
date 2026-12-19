### 监听 未确认交易 及 已确认交易
通过端到端单测来模拟
```zsh
cd monitor

go test -v -run TestEndToEndTxMonitor
```

结果如下:
```bash
=== RUN   TestEndToEndTxMonitor
📡 [监听器已就绪] 正在监听未确认交易 (tcp://127.0.0.1:28332)...
📡 [监听器已就绪] 正在监听已确认区块 (tcp://127.0.0.1:28333)...

👛 钱包 [testwallet] 已加载

🚀 准备向地址 bcrt1qcklr56pc4x26wtrhx0dwcpv40a4why2u4g5yhs 转账 1.5 BTC...
📤 交易已广播! TxID: f4b5b09d7a1b631dc63642dc05b04d704a4e4b56e78dec9d8cfd23f0e4744b36

⚡ [捕获未确认交易] TxID: f4b5b09d7a1b631dc63642dc05b04d704a4e4b56e78dec9d8cfd23f0e4744b36
   [转出方 From]:
     -> 地址: [bcrt1q0553gd70anuqzlkuew7zypku33zrlf9sr0y8lc] | 金额: 48.49997180 BTC
   [转入方 To]:
     -> 地址: [bcrt1qt0wts5vmavkcqhh3mvu8ljes5ql9egu2pm48xa] | 金额: 46.99994360 BTC
     -> 地址: [bcrt1qcklr56pc4x26wtrhx0dwcpv40a4why2u4g5yhs] | 金额: 1.50000000 BTC
   [矿工费 Fee]: 0.00002820 BTC

⛏️ 正在挖 1 个新区块以确认交易...

⚡ [捕获未确认交易] TxID: 0d28b40b5514400d287862a18ce07a562163cf3e468c3ee03c8b31809a81ee2e
   [转出方 From]:
     -> Coinbase (系统挖矿奖励)
   [转入方 To]:
     -> 地址: [bcrt1qr8hxfmnpgvulealhlqcffr85jdgmmlkj23mnca] | 金额: 50.00002820 BTC

⚡ [捕获未确认交易] TxID: f4b5b09d7a1b631dc63642dc05b04d704a4e4b56e78dec9d8cfd23f0e4744b36
   [转出方 From]:
     -> 地址: [bcrt1q0553gd70anuqzlkuew7zypku33zrlf9sr0y8lc] | 金额: 48.49997180 BTC
   [转入方 To]:
     -> 地址: [bcrt1qt0wts5vmavkcqhh3mvu8ljes5ql9egu2pm48xa] | 金额: 46.99994360 BTC
     -> 地址: [bcrt1qcklr56pc4x26wtrhx0dwcpv40a4why2u4g5yhs] | 金额: 1.50000000 BTC
   [矿工费 Fee]: 0.00002820 BTC

✅ [捕获已确认新区块] BlockHash: 20473c9a4c5fdd50e9bd9126ea7a020c2d6d0ba8494eeb15c7d92f1c7ac1cd36
   区块高度: 105 | 交易总数: 2
   --- 区块内交易 [1/2] TxID: 0d28b40b5514400d287862a18ce07a562163cf3e468c3ee03c8b31809a81ee2e ---
   [转出方 From]:
     -> Coinbase (系统挖矿奖励)
   [转入方 To]:
     -> 地址: [bcrt1qr8hxfmnpgvulealhlqcffr85jdgmmlkj23mnca] | 金额: 50.00002820 BTC
   --- 区块内交易 [2/2] TxID: f4b5b09d7a1b631dc63642dc05b04d704a4e4b56e78dec9d8cfd23f0e4744b36 ---
   [转出方 From]:
     -> 地址: [bcrt1q0553gd70anuqzlkuew7zypku33zrlf9sr0y8lc] | 金额: 48.49997180 BTC
   [转入方 To]:
     -> 地址: [bcrt1qt0wts5vmavkcqhh3mvu8ljes5ql9egu2pm48xa] | 金额: 46.99994360 BTC
     -> 地址: [bcrt1qcklr56pc4x26wtrhx0dwcpv40a4why2u4g5yhs] | 金额: 1.50000000 BTC
   [矿工费 Fee]: 0.00002820 BTC

🎉 端到端全自动监听测试全部通过！
```
