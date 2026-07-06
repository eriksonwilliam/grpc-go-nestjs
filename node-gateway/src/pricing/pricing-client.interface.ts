export interface GetQuoteInput {
  productId: string;
  quantity: number;
  coupon: string;
}

export interface Quote {
  productId: string;
  quantity: number;
  unitPriceCents: number;
  subtotalCents: number;
  discountCents: number;
  totalCents: number;
}

/** Port de saida: cliente do servico de pricing (implementado via gRPC). */
export interface PricingClient {
  getQuote(input: GetQuoteInput): Promise<Quote>;
}

export const PRICING_CLIENT = Symbol('PRICING_CLIENT');
