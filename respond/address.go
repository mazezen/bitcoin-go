package respond

type SendToAddressResult struct {
	Txid      string `json:"txid"`
	FeeReason string `json:"fee reason"`
}
