package mockapi

import "github.com/bwmarrin/snowflake"

const (
	projectIDNodeID = 0
	base62Alphabet  = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

var projectIDGenerator = newProjectIDGenerator()

func newProjectIDGenerator() *snowflake.Node {
	node, err := snowflake.NewNode(projectIDNodeID)
	if err != nil {
		panic("initialize snowflake node: " + err.Error())
	}
	return node
}

func newProjectID() string {
	return encodeBase62(uint64(projectIDGenerator.Generate()))
}

func encodeBase62(value uint64) string {
	if value == 0 {
		return "0"
	}

	var encoded [11]byte
	index := len(encoded)
	for value > 0 {
		index--
		encoded[index] = base62Alphabet[value%62]
		value /= 62
	}
	return string(encoded[index:])
}
