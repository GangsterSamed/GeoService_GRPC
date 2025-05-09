package client

import (
	"context"
	"fmt"
	"net/rpc"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/internal/models"
	"time"
)

type RPCClient struct {
	BaseClient
	client *rpc.Client
}

func NewRPCClient(addr string, timeout time.Duration) (*RPCClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	var client *rpc.Client
	var err error
	done := make(chan struct{})

	go func() {
		client, err = rpc.DialHTTP("tcp", addr)
		close(done)
	}()

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("RPC connection timeout")
	case <-done:
		if err != nil {
			return nil, fmt.Errorf("RPC connection failed: %w", err)
		}
	}

	return &RPCClient{
		BaseClient: BaseClient{timeout: timeout},
		client:     client,
	}, nil
}

func (c *RPCClient) AddressSearch(query string) ([]*models.Address, error) {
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

func (c *RPCClient) GeoCode(lat, lng string) ([]*models.Address, error) {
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

func (c *RPCClient) Close() error {
	return c.client.Close()
}
