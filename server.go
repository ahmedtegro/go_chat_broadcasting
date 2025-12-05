package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"sync"
)

type Client struct {
	ID   string
	Conn net.Conn
}

type Server struct {
	mu        sync.Mutex
	clients   map[string]Client
	broadcast chan BroadcastEvent
}

type BroadcastEvent struct {
	SenderID string
	Msg      string
}

func NewServer() *Server {
	return &Server{
		clients:   make(map[string]Client),
		broadcast: make(chan BroadcastEvent),
	}
}

// Broadcast goroutine (excludes sender)
func (s *Server) startBroadcasting() {
	go func() {
		for ev := range s.broadcast {
			s.mu.Lock()
			for id, client := range s.clients {
				if id == ev.SenderID {
					continue // no self-echo
				}
				fmt.Fprintln(client.Conn, ev.Msg)
			}
			s.mu.Unlock()
		}
	}()
}

func (s *Server) handleClient(client Client) {
	reader := bufio.NewScanner(client.Conn)

	// Notify others
	joinMsg := fmt.Sprintf("User [%s] joined.", client.ID)
	fmt.Println(joinMsg)
	s.broadcast <- BroadcastEvent{SenderID: client.ID, Msg: joinMsg}

	for reader.Scan() {
		text := reader.Text()
		if text == "exit" {
			break
		}

		msg := fmt.Sprintf("[%s]: %s", client.ID, text)
		fmt.Println(msg)
		s.broadcast <- BroadcastEvent{SenderID: client.ID, Msg: msg}
	}

	// Remove client on exit
	s.mu.Lock()
	delete(s.clients, client.ID)
	s.mu.Unlock()

	leaveMsg := fmt.Sprintf("User [%s] left.", client.ID)
	fmt.Println(leaveMsg)
	s.broadcast <- BroadcastEvent{SenderID: client.ID, Msg: leaveMsg}

	client.Conn.Close()
}

func main() {
	server := NewServer()
	server.startBroadcasting()

	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	fmt.Println("Chat server running on port 1234...")

	idCounter := 1

	for {
		conn, err := listener.Accept()
		if err != nil {
			continue
		}

		clientID := fmt.Sprintf("Client%d", idCounter)
		idCounter++

		client := Client{
			ID:   clientID,
			Conn: conn,
		}

		server.mu.Lock()
		server.clients[clientID] = client
		server.mu.Unlock()

		go server.handleClient(client)
	}
}
