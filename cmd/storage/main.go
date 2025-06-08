package main

import (
	"flag"
	"fmt"
	"google.golang.org/grpc"
	"log"
	"net"
	"strconv"
	"tritontube/internal/proto"
	"tritontube/internal/storage"
)

func main() {
	host := flag.String("host", "localhost", "Host address for the server")
	port := flag.Int("port", 8090, "Port number for the server")
	flag.Parse()

	// Validate arguments
	if *port <= 0 {
		panic("Error: Port number must be positive")
	}

	if flag.NArg() < 1 {
		fmt.Println("Usage: storage [OPTIONS] <baseDir>")
		fmt.Println("Error: Base directory argument is required")
		return
	}
	baseDir := flag.Arg(0)

	fmt.Println("Starting storage server...")
	fmt.Printf("Host: %s\n", *host)
	fmt.Printf("Port: %d\n", *port)
	fmt.Printf("Base Directory: %s\n", baseDir)

	address := *host + ":" + strconv.Itoa(*port)
	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalln("Error starting storage server:", err)
	}
	fmt.Println("Starting storage server on:", address)

	s := grpc.NewServer()
	storageServer := storage.NewStorageServer(baseDir)
	proto.RegisterVideoFileStorageServiceServer(s, storageServer)
	if err := s.Serve(listener); err != nil {
		log.Fatalf("failed to serve on grpc server: %v", err)
	}
}
