package core

import (
	"fmt"
	"log"
	"testing"
)

// go:generate go test -v -run TestCall
func TestCall(t *testing.T) {
	reply := ""
	err := Call("getbestblockhash", []interface{}{}, &reply)
	if err != nil {
		log.Fatalf("call get bestBlockHash failed: %v", err)
	}
	fmt.Printf("the latest block hash: %s", reply)
}
