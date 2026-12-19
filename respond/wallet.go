package respond

type CreateWalletResult struct {
	Name    string   `json:"name"`
	Warning []string `json:"warning"`
}
