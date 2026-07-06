import { Module } from '@nestjs/common';
import { AppController } from './app.controller';
import { PricingController } from './pricing/pricing.controller';
import { GrpcPricingClient } from './pricing/grpc-pricing.client';
import { PRICING_CLIENT } from './pricing/pricing-client.interface';

@Module({
  controllers: [AppController, PricingController],
  providers: [{ provide: PRICING_CLIENT, useClass: GrpcPricingClient }],
})
export class AppModule {}
