package control

import (
	"fmt"
	"testing"

	"github.com/mazezen/bitcoin-go/utils"
)

// go:generate go test -v -run TestGetMemoryInfo
func TestGetMemoryInfo(t *testing.T) {
	mir, err := GetMemoryInfo("")
	if err != nil {
		t.Fatalf("获取内存使用情况失败: %v", err)
	}

	fmt.Printf("total size: %v KB\n", mir.Locked.Total/utils.KB)
	fmt.Printf("user size: %v KB\n", mir.Locked.Used/utils.KB)
	fmt.Printf("free size: %v KB\n", mir.Locked.Free/utils.KB)
	fmt.Printf("locked size: %v KB\n", mir.Locked.Locked/utils.KB)
	fmt.Printf("chunks fress size: %v\n", mir.Locked.ChunksFree)
	fmt.Printf("chunks used size: %v\n", mir.Locked.ChunksUsed)
}
