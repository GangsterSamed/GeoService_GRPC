package client

import (
	"context"
	"fmt"
	"google.golang.org/grpc"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/internal/models"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/proto"
	"time"
)

type GRPCClient struct {
	BaseClient
	conn   *grpc.ClientConn
	client proto.GeoServiceClient
}

func NewGRPCClient(addr string, timeout time.Duration) (*GRPCClient, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	conn, err := grpc.DialContext(ctx, addr, grpc.WithInsecure(), grpc.WithBlock())
	if err != nil {
		return nil, fmt.Errorf("gRPC connection failed: %w", err)
	}

	return &GRPCClient{
		BaseClient: BaseClient{timeout: timeout},
		conn:       conn,
		client:     proto.NewGeoServiceClient(conn),
	}, nil
}

func (c *GRPCClient) AddressSearch(query string) ([]*models.Address, error) {
	ctx, cancel := c.withTimeout(context.Background())
	defer cancel()

	resp, err := c.client.AddressSearch(ctx, &proto.SearchRequest{Query: query})
	if err != nil {
		return nil, fmt.Errorf("gRPC AddressSearch failed: %w", err)
	}

	// Конвертация proto.Address -> models.Address
	var addresses []*models.Address
	for _, a := range resp.Addresses {
		addresses = append(addresses, &models.Address{
			City:   a.City,
			Street: a.Street,
			House:  a.House,
			Lat:    a.Lat,
			Lon:    a.Lon,
		})
	}

	if len(addresses) == 0 {
		return nil, nil
	}

	return addresses, nil
}

func (c *GRPCClient) GeoCode(lat, lng string) ([]*models.Address, error) {
	ctx, cancel := c.withTimeout(context.Background())
	defer cancel()

	resp, err := c.client.GeoCode(ctx, &proto.GeoRequest{Lat: lat, Lng: lng})
	if err != nil {
		return nil, fmt.Errorf("gRPC GeoCode failed: %w", err)
	}

	var addresses []*models.Address
	for _, a := range resp.Addresses {
		addresses = append(addresses, &models.Address{
			City:   a.City,
			Street: a.Street,
			House:  a.House,
			Lat:    a.Lat,
			Lon:    a.Lon,
		})
	}

	if len(addresses) == 0 {
		return nil, nil
	}

	return addresses, nil
}

func (c *GRPCClient) Close() error {
	return c.conn.Close()
}
