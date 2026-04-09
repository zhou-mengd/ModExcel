package utils

import (
	"fmt"
	"github.com/bwmarrin/snowflake"
	"os"
)

type SnowNode struct {
	node *snowflake.Node
}

var s *SnowNode

func GenerateTaskId() string {
	return s.node.Generate().String()
}

func init() {
	node, err := snowflake.NewNode(1)
	if err != nil {
		fmt.Println("snowflake init failed", err.Error())
		os.Exit(1)
	}
	s = &SnowNode{node: node}
}