### 交易广播
> 选币 -> 构建原始交易 -> 签名 -> 广播 -> 挖块确认.

```zsh
cd transfer

go test -v -run TestRawTransactionFullFlow
```

```bash
=== RUN   TestRawTransactionFullFlow
1. [选币成功] TxID=f4b5b09d7a1b631dc63642dc05b04d704a4e4b56e78dec9d8cfd23f0e4744b36, Vout=0, 金额=46.99994360 BTC
2. [构建未签名交易] Hex长度=226
3. [签名完成] Complete=true
4. [广播成功] TxID=6c05f9546d5be1fbe58f825843dce4e0e43edc40a680fde107e2730b0f6b10a3 (已进入内存池)
5. [上链确认] 区块哈希=3b671d50ccf36f95668c4f34f5a95f2997769bb4f1ad302e8b22accd05656319, 确认数=1
```
