package main

import (
	"fmt"
	"net"
	"net/rpc"
	"sync"
)

var (
	history   []Message
	clients   = make(map[int]bool) 
	mu        sync.Mutex
	broadcast = make(chan Message, 100)
)

type ChatServer struct{}


func (c *ChatServer) Join(id *int, reply *[]Message) error {
	mu.Lock()
	clients[*id] = true
	*reply = history 
	mu.Unlock()

	
	broadcast <- Message{
		Sender: *id,
		Body:   fmt.Sprintf("User %d joined", *id),
	}

	return nil
}


func (c *ChatServer) Send(msg Message, reply *bool) error {
	mu.Lock()
	history = append(history, msg)
	mu.Unlock()

	
	broadcast <- msg

	*reply = true
	return nil
}


func (c *ChatServer) GetHistory(_ *struct{}, reply *[]Message) error {
	mu.Lock()
	*reply = history
	mu.Unlock()
	return nil
}

func startBroadcaster() {
	go func() {
		for msg := range broadcast {
			mu.Lock()
			for id := range clients {
				fmt.Printf("[To User %d]: %s\n", id, msg.Body)
			}
			mu.Unlock()
		}
	}()
}

func main() {
	rpc.Register(new(ChatServer))

	ln, err := net.Listen("tcp", ":9000")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	startBroadcaster()

	fmt.Println("Server running on :9000")
	for {
		conn, _ := ln.Accept()
		go rpc.ServeConn(conn)
	}
}




