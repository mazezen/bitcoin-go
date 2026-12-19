package respond

type RpcInfoResult struct {
	ActiveCommands []*ActiveCommandsObj `json:"active_commands"`
	Logpath        string               `json:"logpath"`
}

type ActiveCommandsObj struct {
	Method   string `json:"method"`
	Duration int64  `json:"duration"`
}
