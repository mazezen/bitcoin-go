package transfer

import (
	"github.com/mazezen/bitcoin-go/core"

	"github.com/shopspring/decimal"
)

// TxInput 交易输入
type TxInput struct {
	Txid string `json:"txid"`
	Vout uint32 `json:"vout"`
}

// FundRawTxResult 选币与找零返回结果
type FundRawTxResult struct {
	Hex       string          `json:"hex"`
	Fee       decimal.Decimal `json:"fee"`
	ChangePos int             `json:"changepos"`
}

// SignRawTxResult 签名返回结果
type SignRawTxResult struct {
	Hex      string `json:"hex"`
	Complete bool   `json:"complete"`
}

// 1. CreateRawTransaction 创建未选币的原始交易
// https://developer.bitcoin.org/reference/rpc/createrawtransaction.html
func CreateRawTransaction(inputs []TxInput, outputs map[string]decimal.Decimal) (string, error) {
	if inputs == nil {
		inputs = []TxInput{}
	}
	var rawHex string
	err := core.Call("createrawtransaction", []interface{}{inputs, outputs}, &rawHex)
	return rawHex, err
}

// 2. FundRawTransaction 自动补充 UTXO 输入、手续费与找零
// https://developer.bitcoin.org/reference/rpc/fundrawtransaction.html
func FundRawTransaction(rawHex string) (*FundRawTxResult, error) {
	var res FundRawTxResult
	if err := core.Call("fundrawtransaction", []interface{}{rawHex}, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// 3. SignRawTransactionWithWallet 使用本地钱包私钥签名
// https://developer.bitcoin.org/reference/rpc/signrawtransactionwithwallet.html
func SignRawTransactionWithWallet(fundedHex string) (*SignRawTxResult, error) {
	var res SignRawTxResult
	if err := core.Call("signrawtransactionwithwallet", []interface{}{fundedHex}, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

// 4. SendRawTransaction 广播已签名的交易到网络
// https://developer.bitcoin.org/reference/rpc/sendrawtransaction.html
func SendRawTransaction(signedHex string) (string, error) {
	var txid string
	err := core.Call("sendrawtransaction", []interface{}{signedHex}, &txid)
	return txid, err
}

type utxoItem struct {
	Txid          string          `json:"txid"`
	Vout          uint32          `json:"vout"`
	Address       string          `json:"address"`
	Amount        decimal.Decimal `json:"amount"`
	Confirmations int64           `json:"confirmations"`
	Spendable     bool            `json:"spendable"`
}

// ListunSpent
// https://developer.bitcoin.org/reference/rpc/listunspent.html
func ListunSpent(minconf int64, maxconf int64) ([]*utxoItem, error) {
	args := []interface{}{minconf, maxconf}
	var utxos []*utxoItem
	if err := core.Call("listunspent", args, &utxos); err != nil {
		return nil, err
	}
	return utxos, nil
}
