## bitcoin-go

通过调用<a href="https://developer.bitcoin.org/reference/rpc/index.html">Bitcoin Core RPC</a>接口,实现与比特链进行交互, 开发类似 `钱包与资金网关` 或 `数据索引与链上分析`等项目. 此项目为 <a href="https://go.dev/">Go</a>与<a href="https://developer.bitcoin.org/reference/rpc/index.html">Bitcoin Core RPC</a>调用示例,只做演示如何在<a href="https://go.dev/">Go</a>项目中调用<a href="https://developer.bitcoin.org/reference/rpc/index.html">Bitcoin Core RPC</a>接口


开始前准备,请看<a href="./pre_readme.md">准备工作</a>


### 编写 RPC 代码
调用的 RPC 接口列表,请查看 <a href="./functions.md">functions.md</a>


### 监听交易
> 监听未确认交易 和 已确认交易.查阅 <a href="./monitor.md">monitor.md</a>

### 交易广播
> 选币 -> 构建原始交易 -> 签名 -> 广播 -> 挖块确认. 查阅 <a href="./transfer.md">transfer.md</a>


### 区块浏览器

| 工具           | 侧重点                           | 适用场景                         | 入口                                   |
| -------------- | -------------------------------- | -------------------------------- | -------------------------------------- |
| Blockchain.com | 综合行情、图表与基础查询         | 快速查看最新区块、交易和市场概览 | https://www.blockchain.com/zh/explorer |
| Bitcoin.com    | 区块列表、矿池归属与工具         | 查最新出块矿池、解码交易         | https://www.bitcoin.com/zh/explorer/   |
| Blockstream    | 开源、轻量、支持 Tor 与无追踪    | 注重隐私和协议层细节核对         | https://blockstream.info/              |
| Mempool.space  | 内存池可视化、费率估算、区块预测 | 看待确认排队、算手续费（sat/vB） | https://mempool.space/zh/              |


通过调用Bitcoin Core RPC接口,实现与比特链进行交互, 开发类似 `钱包与资金网关` 或 `数据索引与链上分析`等项目. 
