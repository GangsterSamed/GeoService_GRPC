package client

import (
	"log"
	"os"
	"time"
)

const defaultTimeout = 10 * time.Second

type GeoClientFactory interface {
	CreateClient() (GeoClient, error)
}

func NewGeoClientFactory() GeoClientFactory {
	protocol := os.Getenv("RPC_PROTOCOL")
	log.Printf("Creating client for protocol: %s", protocol)
	switch protocol {
	case "grpc":
		return &GRPCClientFactory{}
	case "json-rpc":
		return &JSONRPCClientFactory{}
	default: // "rpc"
		return &RPCClientFactory{}
	}
}

type RPCClientFactory struct{}

func (f *RPCClientFactory) CreateClient() (GeoClient, error) {
	return NewRPCClient(os.Getenv("RPC_SERVER_ADDR"), defaultTimeout)
}

type JSONRPCClientFactory struct{}

func (f *JSONRPCClientFactory) CreateClient() (GeoClient, error) {
	return NewJSONRPCClient(os.Getenv("JSONRPC_SERVER_ADDR"), defaultTimeout)
}

type GRPCClientFactory struct{}

func (f *GRPCClientFactory) CreateClient() (GeoClient, error) {
	return NewGRPCClient(os.Getenv("GRPC_SERVER_ADDR"), defaultTimeout)
}
