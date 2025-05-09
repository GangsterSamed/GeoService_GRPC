package client

import (
	"context"
	"fmt"
	"net/rpc"
	"net/rpc/jsonrpc"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/internal/models"
	"time"
)

type JSONRPCClient struct {
	BaseClient
	client *rpc.Client
}

func NewJSONRPCClient(addr string, timeout time.Duration) (*JSONRPCClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	var client *rpc.Client
	var err error
	done := make(chan struct{})

	go func() {
		client, err = jsonrpc.Dial("tcp", addr)
		close(done)
	}()

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("JSON-RPC connection timeout")
	case <-done:
		if err != nil {
			return nil, fmt.Errorf("JSON-RPC connection failed: %w", err)
		}
	}

	return &JSONRPCClient{
		BaseClient: BaseClient{timeout: timeout},
		client:     client,
	}, nil
}

func (c *JSONRPCClient) AddressSearch(query string) ([]*models.Address, error) {
	var reply []*models.Address
	args := &models.SearchArgs{Query: query}

	err := c.client.Call("GeoService.AddressSearch", args, &reply)
	if err != nil {
		return nil, fmt.Errorf("RPC AddressSearch failed: %w", err)
	}

	if len(reply) == 0 {
		return nil, fmt.Errorf("no addresses found")
	}

	return reply, nil
}

func (c *JSONRPCClient) GeoCode(lat, lng string) ([]*models.Address, error) {
	var reply []*models.Address
	args := &models.GeoArgs{
		Lat: lat,
		Lng: lng,
	}

	err := c.client.Call("GeoService.GeoCode", args, &reply)
	if err != nil {
		return nil, fmt.Errorf("RPC call failed: %w", err)
	}

	if len(reply) == 0 {
		return nil, fmt.Errorf("no addresses found")
	}

	return reply, nil
}

func (c *JSONRPCClient) Close() error {
	return c.client.Close()
}
