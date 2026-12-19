## <b>1. 开始前准备</b>

比特币价格非常高,在开发阶段如果直接使用真实的比特币,那将是非常昂贵的.采用在开发环境部署一个`regtest(回归测试网络)`.

`regtest`是`Bitcoin`内存的回归测试网络,可以在本地搭建完全独立的虚拟比特币环境.它无需联网同步账本,不占磁盘空间,且可以一秒内生成任意数量的虚拟测试币,非常适合调用<a href="https://developer.bitcoin.org/reference/rpc/index.html">Bitcoin Core RPC</a>接口

点击<a href="https://bitcoin.org/en/download">Bitcoin Core</a>找到自己系统对应版本即可下载.

现在完通过 `bitcoind -regtest` 启动一个回归测试网络.它是一个完全隔离的本地私有网络,区块高度从 0(创世区块)开始,所有的数据都只存在你本地硬盘的 `regtest` 文件夹中,不会连接到互联网上的任何其他节点. `regtest`位置:

* Linux:   默认在 ~/.bitcoin/regtest
* MacOS:   默认在 ~/Library/Application/Support/Bitcoin/regest
* Windows: 默认在 %APPDATA%\Bitcoin\regest
> Tips: 如果把本地链玩乱了, 停止节点后,直接删除数据目录下的 `regtest`文件夹后,重新启动即可恢复纯净环境.

<b>演示Mac系统如何下载Bitcoin Core</b>
> 如果你主要是为了开发和调用 RPC 接口(如使用 bitcoind 和 bitcoind-cli), 强烈推荐使用 <a href="https://brew.sh/">Homebrew</a>安装. 如果你需要桌面图形界面,可以直接下载官方的 ARM64(M系列芯片) 安装包

通过 Homebrew 安装会自动匹配 M 系列芯片的原生架构, 且会自动把 `bitcoind` 和 `bitcoin-cli` 配置到系统环境变量中,终端既可随时使用.

1. 安装命令
```zsh
brew install bitcoin
```

安装成功提示:
```zsh
To start bitcoin now and restart at login:
  brew services start bitcoin
Or, if you don't want/need a background service you can just run:
  /opt/homebrew/opt/bitcoin/bin/bitcoind    
```
可执行文件: /opt/homebrew/opt/bitcoin/bin/bitcoind
数据与配置文件目录: ~/Library/Application Support/Bitcoin

2. 查看版本验证是否安装成功
```zsh
bitcoind --version # 或者

bitcoin-cli --version
```

注意:

* brew services start bitcoin 命令是把 Bitcoin Core 注册为 macOS 的后台守护进程(开机自启, 后台静默预行).个人不建议, 因为只在开发阶段使用.
* bitcoind -daemon 手动后台启动 (建议)
* bitcoind -printtoconsole 前台启动 (方便调用 RPC 过程中实时看日志)


1. Regtest 本地回归测试网,本地开发项目(推荐)
```zsh
bitcoind -regtest daemon
```

2. Testnet (公共测试网)
```zsh 
bitcoind -testnet -daemon
```

3. 比特币主网 (Mainnet),会下载主网全量区块,并默认主网的 RPC 端口 (8332)
```zsh
bitcoind -daemon
```

如果启动非要对接主网,并且存储空间有限,可以启动 <a href="https://bitcoin.org/en/full-node#reduce-storage">enable pruning</a> (修剪功能), 将存储需求降低到大约 7GB.
```zsh
bitcoind -prune=7000 -daemon
```

除了主网、Testnet 和 Regtest，还有 Signet（签名测试网），它的出块速度比公共 Testnet 稳定得多，也不会动辄被测试币垃圾交易塞满.(没试过)
```zsh
bitcoind -signet -daemon
```

在 ~/Library/Application Support/Bitcoin 目录下新建 `bitcoin.conf` 配置文件
> 配置文件参数说明: https://bitcoin.org/en/full-node#configuration-tuning

```vim
# 全局生效：启动即进入本地回归测试模式
regtest=1
daemon=1
server=1

# 仅针对 regtest 网络生效的配置区块
[regtest]
rpcuser=myuser
rpcpassword=mypassword
rpcallowip=127.0.0.1
rpcbind=127.0.0.1
rpcport=18443
fallbackfee=0.0002
# 推送新进入内存池的交易（未确认交易）
zmqpubhashtx=tcp://127.0.0.1:28332
# 推送新挖出的区块（已确认交易）
zmqpubhashblock=tcp://127.0.0.1:2833
```

1. 启动节点
```zsh
bitcoind
```

2. 验证启动成功. 
获取区块区块数量, 应该是 `0`
```zsh
bitcoin-cli getblockcount   
```

3. 关闭节点
```zsh
bitcoin-cli stop
```
> 关闭节点之后, 再执行 2 就无法获取区块数量. 报错信息如下:

bitcoin-cli getblockcount
error: Error while attempting to communicate with server 127.0.0.1:18443 (Could not connect to the server)

Make sure the bitcoind server is running and that you are connecting to the correct RPC port.
Use "bitcoin-cli -help" for more info.

<b>提示</b>
> 如果启动过 `bitcoind` 修改 bitcoin.conf 后,需要先停止旧进程 `bitcoin-cli stop`, 再重新运行 `bitcoind`, 新配置才会生效.

<hr>


## 2. <b>生成地址, 和 比特币 以供测试</b> (可以通过 RPC 来完成, 非必要)
1. 创建并加载一个默认钱包 (比如命名为 test)
```zsh
bitcoin-cli createwallet "test"
```

2. 生成第一个地址, 并存入变量 ADDR1
```zsh
ADDR1 = $(bitcoin-cli getnewaddress)
echo "地址1: $ADDR1"
```
3. 生成第二个地址，并存入变量 ADDR2
```zsh
ADDR2=$(bitcoin-cli getnewaddress)
echo "地址2: $ADDR2"
```
4. 挖出 101 个区块，并把奖励发给 ADDR1
```zsh
bitcoin-cli generatetoaddress 101 "$ADDR1"
```
