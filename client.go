package main

import (
	"bufio"
	"fmt"
	"net/rpc"
	"os"
	"time"
)

func main() {
	client, err := rpc.Dial("tcp", "localhost:9000")
	if err != nil {
		fmt.Println("Cannot connect to server:", err)
		return
	}

	var id int
	fmt.Print("Enter your ID: ")
	fmt.Scan(&id)

	var history []Message
	err = client.Call("ChatServer.Join", &id, &history)
	if err != nil {
		fmt.Println("Join error:", err)
		return
	}

	
	for _, msg := range history {
		fmt.Println(msg.Body)
	}

	
	go func() {
		for {
			var newHistory []Message
			err := client.Call("ChatServer.GetHistory", &struct{}{}, &newHistory)
			if err == nil && len(newHistory) > len(history) {
				for _, msg := range newHistory[len(history):] {
					
					if msg.Sender != id {
						fmt.Println(msg.Body)
					}
				}
				history = newHistory
			}
			time.Sleep(1 * time.Second)
		}
	}()


	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Type your messages and press Enter. Ctrl+C to quit.")
	for scanner.Scan() {
		text := scanner.Text()
		if text == "" {
			continue
		}
		send := Message{Sender: id, Body: text}
		var ok bool
		err = client.Call("ChatServer.Send", send, &ok)
		if err != nil {
			fmt.Println("Send error:", err)
			break
		}
	}
}

