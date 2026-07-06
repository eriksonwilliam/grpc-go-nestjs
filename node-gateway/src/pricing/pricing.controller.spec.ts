import {
  BadRequestException,
  InternalServerErrorException,
  NotFoundException,
} from '@nestjs/common';
import { status } from '@grpc/grpc-js';
import { PricingController } from './pricing.controller';
import type { PricingClient, Quote } from './pricing-client.interface';

const sampleQuote: Quote = {
  productId: 'teclado',
  quantity: 2,
  unitPriceCents: 12990,
  subtotalCents: 25980,
  discountCents: 2598,
  totalCents: 23382,
};

function controllerWith(getQuote: PricingClient['getQuote']): PricingController {
  return new PricingController({ getQuote });
}

describe('PricingController', () => {
  it('retorna a cotacao do servico de pricing', async () => {
    const controller = controllerWith(async () => sampleQuote);
    await expect(
      controller.getQuote({ productId: 'teclado', quantity: '2', coupon: 'SAVE10' }),
    ).resolves.toEqual(sampleQuote);
  });

  it('usa string vazia quando o cupom e omitido', async () => {
    let received = '';
    const controller = controllerWith(async (input) => {
      received = input.coupon;
      return sampleQuote;
    });
    await controller.getQuote({ productId: 'teclado', quantity: '2' });
    expect(received).toBe('');
  });

  it('exige productId (400)', async () => {
    const controller = controllerWith(async () => sampleQuote);
    await expect(controller.getQuote({ quantity: '2' })).rejects.toBeInstanceOf(
      BadRequestException,
    );
  });

  it('valida quantity (400)', async () => {
    const controller = controllerWith(async () => sampleQuote);
    await expect(
      controller.getQuote({ productId: 'teclado', quantity: '0' }),
    ).rejects.toBeInstanceOf(BadRequestException);
    await expect(
      controller.getQuote({ productId: 'teclado', quantity: 'abc' }),
    ).rejects.toBeInstanceOf(BadRequestException);
  });

  it('mapeia NOT_FOUND para 404', async () => {
    const controller = controllerWith(async () => {
      throw { code: status.NOT_FOUND };
    });
    await expect(controller.getQuote({ productId: 'x', quantity: '1' })).rejects.toBeInstanceOf(
      NotFoundException,
    );
  });

  it('mapeia INVALID_ARGUMENT para 400', async () => {
    const controller = controllerWith(async () => {
      throw { code: status.INVALID_ARGUMENT };
    });
    await expect(
      controller.getQuote({ productId: 'teclado', quantity: '1' }),
    ).rejects.toBeInstanceOf(BadRequestException);
  });

  it('mapeia erro desconhecido para 500', async () => {
    const controller = controllerWith(async () => {
      throw new Error('boom');
    });
    await expect(
      controller.getQuote({ productId: 'teclado', quantity: '1' }),
    ).rejects.toBeInstanceOf(InternalServerErrorException);
  });
});
