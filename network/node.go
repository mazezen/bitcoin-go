package network

import (
	"github.com/mazezen/bitcoin-go/core"
	"github.com/mazezen/bitcoin-go/respond"
)

type AddNodeCommond string

const (
	AddNodeAdd    AddNodeCommond = "add"    // 添加节点到列表并尝试连接
	AddNodeRemove AddNodeCommond = "remove" // 从列表中移除节点
	AddNodeOnetry AddNodeCommond = "onetry" // 仅尝试连接一次, 不加入列表
)

// AddNode
// https://developer.bitcoin.org/reference/rpc/addnode.html
func AddNode(node string, command AddNodeCommond) error {
	args := []interface{}{node, command}
	return core.Call("addnode", args, nil)
}

// GetAddedNodeInfo
// https://developer.bitcoin.org/reference/rpc/getaddednodeinfo.html
func GetAddedNodeInfo(node string) ([]*respond.AddedNodeInfo, error) {
	var args []any
	if node != "" {
		args = append(args, node)
	}
	var reply []*respond.AddedNodeInfo
	err := core.Call("getaddednodeinfo", args, &reply)
	if err != nil {
		return nil, err
	}
	return reply, nil
}
