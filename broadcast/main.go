package main

import (
	"encoding/json"
	"log"

	maelstrom "github.com/jepsen-io/maelstrom/demo/go"
)

var messages []float64

func HandleBroadcast(node *maelstrom.Node) maelstrom.HandlerFunc {
	return func(msg maelstrom.Message) error {
		body := make(map[string]any)

		response := map[string]string{
			"type": "broadcast_ok",
		}

		if err := json.Unmarshal(msg.Body, &body); err != nil {
			return err
		}

		messgaeRow, ok := body["message"]
		if !ok {
			return node.Reply(msg, response)
		}

		messageInt := messgaeRow.(float64)

		messages = append(messages, messageInt)

		return node.Reply(msg, response)
	}

}

func HandleRead(node *maelstrom.Node) maelstrom.HandlerFunc {
	return func(msg maelstrom.Message) error {
		response := map[string]any{
			"type":     "read_ok",
			"messages": messages,
		}

		return node.Reply(msg, response)
	}
}

func HandleTopology(node *maelstrom.Node) maelstrom.HandlerFunc {
	return func(msg maelstrom.Message) error {
		response := map[string]any{
			"type": "topology_ok",
		}

		return node.Reply(msg, response)
	}
}

func main() {
	node := maelstrom.NewNode()
	node.Handle("broadcast", HandleBroadcast(node))
	node.Handle("read", HandleRead(node))
	node.Handle("topology", HandleTopology(node))

	if err := node.Run(); err != nil {
		log.Fatal(err)
	}
}
