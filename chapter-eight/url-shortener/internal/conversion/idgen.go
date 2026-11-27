package conversion

import (
	"errors"

	"github.com/bwmarrin/snowflake"
)

var node *snowflake.Node

func InitSnowflake(nodeID int64) error {
	snowflakeNode, err := snowflake.NewNode(nodeID)
	if err != nil {
		return err
	}

	node = snowflakeNode

	return nil
}

func GenerateID() (int64, error) {
	if node == nil {
		return 0, errors.New("snowflake node is not initialized")
	}

	return node.Generate().Int64(), nil
}
