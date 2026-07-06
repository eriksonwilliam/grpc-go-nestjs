package pricing_test

import (
	"errors"
	"testing"

	"github.com/eriksonwilliam/grpc-go-nestjs/go-server/internal/pricing"
)

func TestCalculate(t *testing.T) {
	catalog := pricing.Catalog{"teclado": 10000}

	t.Run("valido sem cupom", func(t *testing.T) {
		q, err := pricing.Calculate(catalog, "teclado", 2, "")
		if err != nil {
			t.Fatalf("nao esperava erro: %v", err)
		}
		if q.SubtotalCents != 20000 || q.DiscountCents != 0 || q.TotalCents != 20000 {
			t.Fatalf("cotacao inesperada: %+v", q)
		}
	})

	t.Run("cupom SAVE10", func(t *testing.T) {
		q, _ := pricing.Calculate(catalog, "teclado", 1, "SAVE10")
		if q.DiscountCents != 1000 || q.TotalCents != 9000 {
			t.Fatalf("desconto SAVE10 incorreto: %+v", q)
		}
	})

	t.Run("cupom SAVE20", func(t *testing.T) {
		q, _ := pricing.Calculate(catalog, "teclado", 1, "SAVE20")
		if q.DiscountCents != 2000 || q.TotalCents != 8000 {
			t.Fatalf("desconto SAVE20 incorreto: %+v", q)
		}
	})

	t.Run("cupom desconhecido nao aplica desconto", func(t *testing.T) {
		q, _ := pricing.Calculate(catalog, "teclado", 1, "XPTO")
		if q.DiscountCents != 0 {
			t.Fatalf("nao deveria descontar: %+v", q)
		}
	})

	t.Run("quantidade invalida", func(t *testing.T) {
		if _, err := pricing.Calculate(catalog, "teclado", 0, ""); !errors.Is(err, pricing.ErrInvalidQuantity) {
			t.Fatalf("esperava ErrInvalidQuantity, obtive %v", err)
		}
	})

	t.Run("produto inexistente", func(t *testing.T) {
		if _, err := pricing.Calculate(catalog, "nada", 1, ""); !errors.Is(err, pricing.ErrProductNotFound) {
			t.Fatalf("esperava ErrProductNotFound, obtive %v", err)
		}
	})
}
