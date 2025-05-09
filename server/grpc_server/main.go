package main

import (
	"context"
	"google.golang.org/grpc"
	"log"
	"net"
	"os"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/proto"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoService_GRPC/server/provider"
)

type GeoGRPCServer struct {
	provider provider.GeoProvider
	proto.UnimplementedGeoServiceServer
}

func main() {
	// Создаем адаптер для интерфейса GeoProvider
	geoService := provider.NewGeoService(
		os.Getenv("DADATA_API_KEY"),
		os.Getenv("DADATA_SECRET_KEY"),
	)
	geoProvider := provider.NewGeoProviderAdapter(geoService)

	// Создаем gRPC сервер
	grpcServer := grpc.NewServer()
	proto.RegisterGeoServiceServer(grpcServer, &GeoGRPCServer{
		provider: geoProvider,
	})

	// Запускаем сервер
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	log.Println("gRPC server started on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

func (s *GeoGRPCServer) AddressSearch(ctx context.Context, req *proto.SearchRequest) (*proto.AddressResponse, error) {
	addresses, err := s.provider.AddressSearch(req.Query)
	if err != nil {
		return nil, err
	}

	protoAddresses := make([]*proto.Address, 0, len(addresses))
	for _, addr := range addresses {
		protoAddresses = append(protoAddresses, &proto.Address{
			City:   addr.City,
			Street: addr.Street,
			House:  addr.House,
			Lat:    addr.Lat,
			Lon:    addr.Lon,
		})
	}

	return &proto.AddressResponse{Addresses: protoAddresses}, nil
}

func (s *GeoGRPCServer) GeoCode(ctx context.Context, req *proto.GeoRequest) (*proto.AddressResponse, error) {
	addresses, err := s.provider.GeoCode(req.Lat, req.Lng)
	if err != nil {
		return nil, err
	}

	protoAddresses := make([]*proto.Address, 0, len(addresses))
	for _, addr := range addresses {
		protoAddresses = append(protoAddresses, &proto.Address{
			City:   addr.City,
			Street: addr.Street,
			House:  addr.House,
			Lat:    addr.Lat,
			Lon:    addr.Lon,
		})
	}

	return &proto.AddressResponse{Addresses: protoAddresses}, nil
}
