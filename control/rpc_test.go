package control

import (
	"fmt"
	"testing"
)

// go:generate go test -v -run TestGetRpcInfo
func TestGetRpcInfo(t *testing.T) {
	rir, err := GetRpcInfo()
	if err != nil {
		t.Fatal(err)
	}

	fmt.Printf("logpath: %s\n", rir.Logpath)

	for _, v := range rir.ActiveCommands {
		fmt.Printf("method: %s\n", v.Method)
		fmt.Printf("duration: %d\n", v.Duration)
	}
}
