package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	// Connect
	conn, err := net.Dial("tcp", "localhost:1234")
	if err != nil {
		fmt.Println("Cannot connect:", err)
		return
	}
	defer conn.Close()

	// Receive messages
	go func() {
		serverReader := bufio.NewScanner(conn)
		for serverReader.Scan() {
			fmt.Println(serverReader.Text())
		}
		os.Exit(0)
	}()

	// Send messages
	userReader := bufio.NewReader(os.Stdin)

	fmt.Println("Connected! Type messages or 'exit' to quit.\n")

	for {
		text, _ := userReader.ReadString('\n')
		fmt.Fprintf(conn, text)
	}
}
