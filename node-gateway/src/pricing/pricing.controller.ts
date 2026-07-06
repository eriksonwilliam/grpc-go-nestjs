import {
  BadRequestException,
  Controller,
  Get,
  Inject,
  InternalServerErrorException,
  NotFoundException,
  Query,
} from '@nestjs/common';
import { status } from '@grpc/grpc-js';
import { PRICING_CLIENT, type PricingClient, type Quote } from './pricing-client.interface';

interface QuoteQuery {
  productId?: string;
  quantity?: string;
  coupon?: string;
}

@Controller('quote')
export class PricingController {
  constructor(@Inject(PRICING_CLIENT) private readonly client: PricingClient) {}

  @Get()
  async getQuote(@Query() query: QuoteQuery): Promise<Quote> {
    const { productId, quantity, coupon } = query;
    if (!productId) {
      throw new BadRequestException('productId e obrigatorio');
    }
    const qty = Number(quantity);
    if (!Number.isInteger(qty) || qty <= 0) {
      throw new BadRequestException('quantity deve ser um inteiro positivo');
    }

    try {
      return await this.client.getQuote({ productId, quantity: qty, coupon: coupon ?? '' });
    } catch (err) {
      throw toHttpError(err);
    }
  }
}

/** Mapeia o codigo de status gRPC para uma excecao HTTP do Nest. */
function toHttpError(err: unknown): Error {
  const code = (err as { code?: number }).code;
  if (code === status.NOT_FOUND) {
    return new NotFoundException('produto nao encontrado');
  }
  if (code === status.INVALID_ARGUMENT) {
    return new BadRequestException('requisicao invalida');
  }
  return new InternalServerErrorException('erro ao consultar o servico de pricing');
}
