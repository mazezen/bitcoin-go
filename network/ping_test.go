package network

import (
	"fmt"
	"testing"
)

// go:generate go test -v -run TestPing
func TestPing(t *testing.T) {
	if err := Ping(); err != nil {
		t.Fatal(err)
	}
	fmt.Println("network pass")
}
