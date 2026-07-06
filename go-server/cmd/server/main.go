package main

import (
	"log"
	"net"
	"os"

	pb "github.com/eriksonwilliam/grpc-go-nestjs/go-server/gen/pricingv1"
	"github.com/eriksonwilliam/grpc-go-nestjs/go-server/internal/grpcserver"
	"github.com/eriksonwilliam/grpc-go-nestjs/go-server/internal/pricing"
	"google.golang.org/grpc"
)

func main() {
	catalog := pricing.Catalog{
		"teclado": 12990,
		"mouse":   4990,
		"monitor": 89900,
	}

	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = ":50051"
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}

	srv := grpc.NewServer()
	pb.RegisterPricingServiceServer(srv, grpcserver.New(catalog))

	log.Printf("pricing gRPC ouvindo em %s", addr)
	if err := srv.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
