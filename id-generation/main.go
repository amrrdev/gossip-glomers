package main

import (
	"encoding/json"
	"log"
	"strconv"
	"time"

	maelstrom "github.com/jepsen-io/maelstrom/demo/go"
)

const epoic int64 = 1735689600000

var sequence int64 = 0

func NextSequence() int64 {
	sequence = (sequence + 1) & 0xFFF
	return sequence
}

func Timestamp() int64 {
	now := time.Now().UnixMilli()
	return now - epoic
}

func GenerateID(node *maelstrom.Node) int64 {
	timestamp := Timestamp()
	sequence := NextSequence()
	nodeId, _ := strconv.Atoi(node.ID()[1:])

	return (timestamp << 18) | (int64(nodeId) << 16) | sequence
}

func HandleResponse(node *maelstrom.Node) maelstrom.HandlerFunc {
	return func(msg maelstrom.Message) error {
		body := make(map[string]any)
		if err := json.Unmarshal(msg.Body, &body); err != nil {
			return err
		}

		body["id"] = GenerateID(node)
		body["type"] = "generate_ok"
		return node.Reply(msg, body)
	}
}

func main() {
	node := maelstrom.NewNode()
	node.Handle("generate", HandleResponse(node))
	if err := node.Run(); err != nil {
		log.Fatal(err)
	}
}
