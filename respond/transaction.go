package respond

type DecoderRawTransactionResult struct {
	TxID     string `json:"txid"`
	Hash     string `json:"hash"`
	Size     int    `json:"size"`
	VSize    int    `json:"vsize"`
	Weight   int    `json:"weight"`
	Version  int    `json:"version"`
	LockTime uint32 `json:"locktime"`
	Vin      []Vin  `json:"vin"`
	Vout     []Vout `json:"vout"`
}

type RawTransactionResult struct {
	InActiveChain bool   `json:"in_active_chain,omitempty"`
	Hex           string `json:"hex"`
	Txid          string `json:"txid"`
	Hash          string `json:"hash"`
	Size          int    `json:"size"`
	Vsize         int    `json:"vsize"`
	Weight        int    `json:"weight"`
	Version       uint32 `json:"version"`
	Locktime      uint32 `json:"locktime"`
	Vin           []Vin  `json:"vin"`
	Vout          []Vout `json:"vout"`
	Blockhash     string `json:"blockhash,omitempty"`
	Confirmations uint64 `json:"confirmations,omitempty"`
	Blocktime     int64  `json:"blocktime,omitempty"`
	Time          int64  `json:"time,omitempty"`
}
