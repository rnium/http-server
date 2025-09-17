package main

import (
	"fmt"
	"log"
	"log/slog"
	"net"

	"github.com/rnium/http-server/internal/request"
)

const PORT = "8000"

func main() {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%v", PORT))
	if err != nil {
		log.Fatal("Cannot start server")
	}
	slog.Info("Started server", "port", PORT)
	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal("Cannot accept connection")
		}
		request, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatalf("Cannot parse request from connection. Error %v", err)
		}
		fmt.Printf(
			"Method: %v\nTarget: %v\nVersion: %v",
			request.RequestLine.Method,
			request.RequestLine.Target,
			request.RequestLine.HttpVersion,
		)

	}
}