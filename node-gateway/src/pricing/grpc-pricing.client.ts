/* eslint-disable @typescript-eslint/no-explicit-any */
import { join } from 'node:path';
import { credentials, loadPackageDefinition } from '@grpc/grpc-js';
import { loadSync } from '@grpc/proto-loader';
import type { GetQuoteInput, PricingClient, Quote } from './pricing-client.interface';

/**
 * Adapter concreto: fala gRPC com o servidor Go. Validado via teste de
 * integracao (docker compose), por isso fora da cobertura unitaria.
 */
export class GrpcPricingClient implements PricingClient {
  private readonly stub: any;

  constructor(address: string = process.env.GO_SERVER_ADDR ?? 'localhost:50051') {
    const protoPath = process.env.PROTO_PATH ?? join(process.cwd(), 'proto', 'pricing.proto');
    const definition = loadSync(protoPath, { keepCase: true, longs: Number, defaults: true });
    const pkg = loadPackageDefinition(definition) as any;
    this.stub = new pkg.pricing.v1.PricingService(address, credentials.createInsecure());
  }

  getQuote(input: GetQuoteInput): Promise<Quote> {
    return new Promise((resolve, reject) => {
      this.stub.GetQuote(
        { product_id: input.productId, quantity: input.quantity, coupon: input.coupon },
        (err: unknown, res: any) => {
          if (err) {
            reject(err);
            return;
          }
          resolve({
            productId: res.product_id,
            quantity: res.quantity,
            unitPriceCents: Number(res.unit_price_cents),
            subtotalCents: Number(res.subtotal_cents),
            discountCents: Number(res.discount_cents),
            totalCents: Number(res.total_cents),
          });
        },
      );
    });
  }
}
