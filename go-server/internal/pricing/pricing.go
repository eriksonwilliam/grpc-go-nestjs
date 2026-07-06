package pricing

import "errors"

var (
	ErrProductNotFound = errors.New("produto nao encontrado")
	ErrInvalidQuantity = errors.New("quantidade deve ser maior que zero")
)

// Catalog mapeia o id do produto para o preco unitario (em centavos).
type Catalog map[string]int64

// Quote e o resultado da precificacao.
type Quote struct {
	ProductID      string
	Quantity       int32
	UnitPriceCents int64
	SubtotalCents  int64
	DiscountCents  int64
	TotalCents     int64
}

// Calculate aplica as regras de precificacao (pura, sem I/O).
func Calculate(catalog Catalog, productID string, quantity int32, coupon string) (Quote, error) {
	if quantity <= 0 {
		return Quote{}, ErrInvalidQuantity
	}
	unit, ok := catalog[productID]
	if !ok {
		return Quote{}, ErrProductNotFound
	}
	subtotal := unit * int64(quantity)
	discount := subtotal * int64(discountPercent(coupon)) / 100
	return Quote{
		ProductID:      productID,
		Quantity:       quantity,
		UnitPriceCents: unit,
		SubtotalCents:  subtotal,
		DiscountCents:  discount,
		TotalCents:     subtotal - discount,
	}, nil
}

func discountPercent(coupon string) int {
	switch coupon {
	case "SAVE10":
		return 10
	case "SAVE20":
		return 20
	default:
		return 0
	}
}
