package grpcserver

import (
	"context"
	"errors"
	"testing"

	pb "github.com/eriksonwilliam/grpc-go-nestjs/go-server/gen/pricingv1"
	"github.com/eriksonwilliam/grpc-go-nestjs/go-server/internal/pricing"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestGetQuote(t *testing.T) {
	srv := New(pricing.Catalog{"teclado": 12990})
	ctx := context.Background()

	t.Run("sucesso", func(t *testing.T) {
		quote, err := srv.GetQuote(ctx, &pb.GetQuoteRequest{
			ProductId: "teclado", Quantity: 2, Coupon: "SAVE10",
		})
		if err != nil {
			t.Fatalf("nao esperava erro: %v", err)
		}
		if quote.GetSubtotalCents() != 25980 || quote.GetTotalCents() != 23382 {
			t.Fatalf("cotacao inesperada: %+v", quote)
		}
	})

	t.Run("produto inexistente -> NotFound", func(t *testing.T) {
		_, err := srv.GetQuote(ctx, &pb.GetQuoteRequest{ProductId: "x", Quantity: 1})
		if status.Code(err) != codes.NotFound {
			t.Fatalf("esperava NotFound, obtive %v", status.Code(err))
		}
	})

	t.Run("quantidade invalida -> InvalidArgument", func(t *testing.T) {
		_, err := srv.GetQuote(ctx, &pb.GetQuoteRequest{ProductId: "teclado", Quantity: 0})
		if status.Code(err) != codes.InvalidArgument {
			t.Fatalf("esperava InvalidArgument, obtive %v", status.Code(err))
		}
	})
}

func TestToStatusDefault(t *testing.T) {
	if got := status.Code(toStatus(errors.New("falha inesperada"))); got != codes.Internal {
		t.Fatalf("esperava Internal, obtive %v", got)
	}
}
