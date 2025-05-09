package main

import (
	"log"
	"net"
	"net/rpc"
	"net/rpc/jsonrpc"
	"os"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/server/provider"
)

func main() {
	geoService := provider.NewGeoService(
		os.Getenv("DADATA_API_KEY"),
		os.Getenv("DADATA_SECRET_KEY"),
	)

	err := rpc.RegisterName("GeoService", geoService)
	if err != nil {
		log.Fatal("Failed to register RPC service:", err)
	}

	listener, err := net.Listen("tcp", ":8081")
	if err != nil {
		log.Fatal("Listen error:", err)
	}

	log.Println("JSON-RPC server started on :8081")
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Println("Accept error:", err)
			continue
		}
		go jsonrpc.ServeConn(conn)
	}
}
