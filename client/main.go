package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/gorilla/websocket"
)

const url = "ws://localhost:3000/ws"

func main() {
	conn, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		fmt.Println("Error connecting to server:", err)
		return
	}

	defer conn.Close()

	go func() {
		for {
			_, msg, err := conn.ReadMessage()
			if err != nil {
				fmt.Println("Error reading messages:", err)
				return
			}

			fmt.Println("Server: ", string(msg))
		}

	}()

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("Enter Message...")
		input, _ := reader.ReadString('\n')
		sentence := strings.TrimSpace(input)

		if sentence == "" {
			continue
		}

		if err := conn.WriteMessage(websocket.TextMessage, []byte(sentence)); err != nil {
			fmt.Println("Error writing message:", err)
			break
		}
	}
}
