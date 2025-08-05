package main

import (
	"net"
	"queue/internal/routes"
	"queue/internal/service"
)

func main() {
	port := "8000"
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		panic(err)
	}
	defer listener.Close()
	println("Server is listening on port", port)
	go service.StartQueueWorker()
	for {
		conn, err := listener.Accept()
		if err != nil {
			panic(err)
		}
		println("Accepted connection from", conn.RemoteAddr())
		go routes.HandleConnection(conn)
	}
}
