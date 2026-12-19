package network

import (
	"fmt"
	"testing"
)

// go:generate go test -v -run TestAddNode
func TestAddNode(t *testing.T) {
	node := "127.0.0.1:18444"
	if err := AddNode(node, AddNodeOnetry); err != nil {
		t.Fatalf("尝试连接节点失败: %v\n", err)
	}
	fmt.Println("尝试连接节点成功")

	if err := AddNode(node, AddNodeAdd); err != nil {
		t.Fatalf("尝试添加节点失败: %v\n", err)
	}
	fmt.Println("尝试添加节点成功")

	ani, err := GetAddedNodeInfo(node)
	if err != nil {
		t.Fatalf("获取节点信息失败: %v\n", err)
	}
	for _, v := range ani {
		fmt.Printf("node info: %v\n", v)
	}

	err = AddNode(node, AddNodeRemove)
	if err != nil {
		t.Fatalf("尝试移除节点失败: %v", err)
	}
	fmt.Println("移除添加节点成功")

	ani, err = GetAddedNodeInfo(node)
	if err != nil {
		t.Fatalf("获取节点信息失败: %v\n", err)
	}
	for _, v := range ani {
		fmt.Printf("node info: %v\n", v)
	}
}

// go:generate go test -v -run TestGetAddedNodeInfo
func TestGetAddedNodeInfo(t *testing.T) {
	ani, err := GetAddedNodeInfo("")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range ani {
		fmt.Printf("node info: %v", v)
	}
}
