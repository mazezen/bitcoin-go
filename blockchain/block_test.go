package blockchain

import (
	"fmt"
	"testing"
	"time"

	"github.com/mazezen/bitcoin-go/transaction"
)

// go:generate go test -v -run TestGetBestBlockHash
func TestGetBestBlockHash(t *testing.T) {
	blockHash, err := GetBestBlockHash()
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("The latest block hash: %s", blockHash)
}

// go:generate go test -v -run TestGetBlockVerbose0
func TestGetBlockVerbose0(t *testing.T) {
	blockHash := "0f9188f13cb7b2c71f2a335e3a4fc328bf5beb436012afca590b1a11466e2206"
	verbosity := 0
	result, err := GetBlockVerbose0(blockHash, verbosity)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("result : %s", result)
}

// go:generate go test -v -run TestGetBlockVerbose1
func TestGetBlockVerbose1(t *testing.T) {
	blockHash := "0f9188f13cb7b2c71f2a335e3a4fc328bf5beb436012afca590b1a11466e2206"
	verbosity := 1
	result, err := GetBlockVerbose1(blockHash, verbosity)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("\nhash : %v", result.Hash)
	fmt.Printf("\nconfirmations : %v", result.Confirmations)
	fmt.Printf("\nsize : %v", result.Size)
	fmt.Printf("\nversion : %v", result.Version)
	fmt.Printf("\ntime : %v", time.Unix(result.Time, 0).Format(time.DateTime))
	fmt.Printf("\nnonce : %v", result.Nonce)
	fmt.Printf("\ntx : %v", result.Tx)
}

// go:generate go test -v -run TestGetBlockVerbose2
func TestGetBlockVerbose2(t *testing.T) {
	blockHash := "0f9188f13cb7b2c71f2a335e3a4fc328bf5beb436012afca590b1a11466e2206"
	verbosity := 2
	result, err := GetBlockVerbose2(blockHash, verbosity)
	if err != nil {
		t.Fatal(err)
	}

	fmt.Printf("\nhash : %v", result.Hash)
	fmt.Printf("\nconfirmations : %v", result.Confirmations)
	fmt.Printf("\nsize : %v", result.Size)
	fmt.Printf("\nversion : %v", result.Version)
	fmt.Printf("\ntime : %v", time.Unix(result.Time, 0).Format(time.DateTime))
	fmt.Printf("\nnonce : %v", result.Nonce)

	for _, tx := range result.Tx {
		fmt.Printf("\ntx hash: %v", tx.Hash)
		fmt.Printf("\ntx fee: %v", tx.Fee)
		fmt.Printf("\ntx txid: %v", tx.Txid)
		fmt.Printf("\ntx lock time: %s", time.Unix(int64(tx.LockTime), 0).Format(time.DateOnly))
		fmt.Printf("\ntx lock time: %d", tx.LockTime)
		fmt.Printf("\ntx hex: %v\n", tx.Hex)
		fmt.Println("************************ decode tx hex ************************")
		drtr, err := transaction.DecoderRawTransaction(tx.Hex, false)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Printf("\ndrtr hash: %v", drtr.Hash)
		fmt.Printf("\ndrtr txid: %v", drtr.TxID)

		for _, v := range drtr.Vout {
			fmt.Printf("\ndrtr vout value: %v BTC\n", v.Value)
		}
		fmt.Println("************************ decode tx hex ************************")
	}
}
