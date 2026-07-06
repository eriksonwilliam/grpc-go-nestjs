package grpcserver

import (
	"context"
	"errors"

	pb "github.com/eriksonwilliam/grpc-go-nestjs/go-server/gen/pricingv1"
	"github.com/eriksonwilliam/grpc-go-nestjs/go-server/internal/pricing"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Server implementa o PricingServiceServer gerado pelo protoc.
type Server struct {
	pb.UnimplementedPricingServiceServer
	catalog pricing.Catalog
}

func New(catalog pricing.Catalog) *Server {
	return &Server{catalog: catalog}
}

func (s *Server) GetQuote(_ context.Context, req *pb.GetQuoteRequest) (*pb.Quote, error) {
	quote, err := pricing.Calculate(s.catalog, req.GetProductId(), req.GetQuantity(), req.GetCoupon())
	if err != nil {
		return nil, toStatus(err)
	}
	return &pb.Quote{
		ProductId:      quote.ProductID,
		Quantity:       quote.Quantity,
		UnitPriceCents: quote.UnitPriceCents,
		SubtotalCents:  quote.SubtotalCents,
		DiscountCents:  quote.DiscountCents,
		TotalCents:     quote.TotalCents,
	}, nil
}

// toStatus mapeia erros de dominio para codigos gRPC.
func toStatus(err error) error {
	switch {
	case errors.Is(err, pricing.ErrProductNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, pricing.ErrInvalidQuantity):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
