package main

import (
	"log"
	"net"
	"net/http"
	"net/rpc"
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
	rpc.HandleHTTP()

	listener, err := net.Listen("tcp", ":1234")
	if err != nil {
		log.Fatal("Listen error:", err)
	}

	log.Println("RPC server started on :1234")
	http.Serve(listener, nil)
}
