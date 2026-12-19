package respond

import "github.com/shopspring/decimal"

// GetBlockVerboseTxResult 对应 getblock <blockhash> 1 的完整返回结构
type GetBlockVerbose1TxResult struct {
	Hash          string          `json:"hash"`
	Confirmations int64           `json:"confirmations"`
	Size          int32           `json:"size"`
	StrippedSize  int32           `json:"strippedsize"`
	Weight        int32           `json:"weight"`
	Height        int64           `json:"height"`
	Version       int32           `json:"version"`
	VersionHex    string          `json:"versionHex"`
	MerkleRoot    string          `json:"merkleroot"`
	Tx            []string        `json:"tx"` // verbosity=1 时为Txid数组
	Time          int64           `json:"time"`
	MedianTime    int64           `json:"mediantime"`
	Nonce         uint32          `json:"nonce"`
	Bits          string          `json:"bits"`
	Difficulty    decimal.Decimal `json:"difficulty"`
	Chainwork     string          `json:"chainwork"`
	NTx           int32           `json:"nTx"`
	PreviousHash  string          `json:"previousblockhash,omitempty"`
	NextHash      string          `json:"nextblockhash,omitempty"`
}

// GetBlockVerboseTxResult 对应 getblock <blockhash> 2 的完整返回结构
type GetBlockVerbose2TxResult struct {
	Hash          string           `json:"hash"`
	Confirmations int64            `json:"confirmations"`
	Size          int32            `json:"size"`
	StrippedSize  int32            `json:"strippedsize"`
	Weight        int32            `json:"weight"`
	Height        int64            `json:"height"`
	Version       int32            `json:"version"`
	VersionHex    string           `json:"versionHex"`
	MerkleRoot    string           `json:"merkleroot"`
	Tx            []*BlockTxResult `json:"tx"` // verbosity=2 时为详细交易对象数组
	Time          int64            `json:"time"`
	MedianTime    int64            `json:"mediantime"`
	Nonce         uint32           `json:"nonce"`
	Bits          string           `json:"bits"`
	Difficulty    decimal.Decimal  `json:"difficulty"`
	Chainwork     string           `json:"chainwork"`
	NTx           int32            `json:"nTx"`
	PreviousHash  string           `json:"previousblockhash,omitempty"`
	NextHash      string           `json:"nextblockhash,omitempty"`
}

// BlockTxResult 对应 tx 数组中的单个交易对象（等同于 getrawtransaction verbose=1，外加 fee）
type BlockTxResult struct {
	Hex      string           `json:"hex"`
	Txid     string           `json:"txid"`
	Hash     string           `json:"hash"`
	Size     int32            `json:"size"`
	Vsize    int32            `json:"vsize"`
	Weight   int32            `json:"weight"`
	Version  uint32           `json:"version"`
	LockTime uint32           `json:"locktime"`
	Vin      []Vin            `json:"vin"`
	Vout     []Vout           `json:"vout"`
	Fee      *decimal.Decimal `json:"fee,omitempty"` // Bitcoin Core 22.0+ 新增，coinbase 交易或无 undo 数据时可能缺失
}

// Vin 交易输入
type Vin struct {
	Coinbase    string     `json:"coinbase,omitempty"` // 仅 coinbase(挖矿) 交易存在此字段
	Txid        string     `json:"txid,omitempty"`     // 普通交易引用的前置交易 ID
	Vout        uint32     `json:"vout,omitempty"`     // 普通交易引用的前置输出索引
	ScriptSig   *ScriptSig `json:"scriptSig,omitempty"`
	TxinWitness []string   `json:"txinwitness,omitempty"`
	Sequence    uint32     `json:"sequence"`
	PrevOut     *PrevOut   `json:"prevout,omitempty"` // 仅当 getblock verbosity=3 时返回
}

// PrevOut 仅在 verbosity=3 时附带的前置输出详情
type PrevOut struct {
	Generated    bool            `json:"generated"`
	Height       int64           `json:"height"`
	Value        decimal.Decimal `json:"value"`
	ScriptPubKey ScriptPubKey    `json:"scriptPubKey"`
}

// ScriptSig 解锁脚本
type ScriptSig struct {
	Asm string `json:"asm"`
	Hex string `json:"hex"`
}

// Vout 交易输出
type Vout struct {
	Value        decimal.Decimal `json:"value"`
	N            uint32          `json:"n"`
	ScriptPubKey ScriptPubKey    `json:"scriptPubKey"`
}

// ScriptPubKey 锁定脚本
type ScriptPubKey struct {
	Asm       string   `json:"asm"`
	Desc      string   `json:"desc,omitempty"` // 新版 Bitcoin Core 输出描述符
	Hex       string   `json:"hex"`
	ReqSigs   int      `json:"reqSigs,omitempty"`   // 旧版字段
	Address   string   `json:"address,omitempty"`   // Bitcoin Core 22.0+ 单个地址字段
	Addresses []string `json:"addresses,omitempty"` // Bitcoin Core 22.0 之前版本的多地址数组
	Type      string   `json:"type"`
}

// ExtractAddresses 兼容 Bitcoin Core 22.0+ 的 Address 和旧版的 Addresses
func (s *ScriptPubKey) ExtractAddresses() []string {
	if s.Address != "" {
		return []string{s.Address}
	}
	return s.Addresses
}
