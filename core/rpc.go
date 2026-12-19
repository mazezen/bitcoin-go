package core

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	rpcUrl      string = "http://127.0.0.1:18443"
	rpcUser     string = "root"
	rpcPassword string = "123456"
)

// rpcResponse 用于解析 Bitcoin Core 返回的标准结构
type rpcResponse struct {
	Result json.RawMessage `json:"result"`
	Error  interface{}     `json:"error"`
	ID     string          `json:"id"`
}

func Call(method string, args []interface{}, reply interface{}) error {
	// Bitcoin Core 要求无参数时, params 必须是 [] 而不是 null
	if args == nil {
		args = []interface{}{}
	}

	payload := map[string]interface{}{
		"jsonrpc": "1.0",
		"id":      "gocall",
		"method":  method,
		"params":  args,
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("POST", rpcUrl, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.SetBasicAuth(rpcUser, rpcPassword)

	client := &http.Client{
		Timeout: 60 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP error %d: %s", resp.StatusCode, string(respBytes))
	}

	var rpcResp rpcResponse
	if err := json.Unmarshal(respBytes, &rpcResp); err != nil {
		return err
	}

	if rpcResp.Error != nil {
		return fmt.Errorf("RPC error: %v", rpcResp.Error)
	}

	// 将 result 反序列到调用者传入的reply 指针中
	if reply != nil {
		return json.Unmarshal(rpcResp.Result, reply)
	}

	return nil
}
