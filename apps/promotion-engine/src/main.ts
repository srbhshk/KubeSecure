import 'reflect-metadata';
import { NestFactory } from '@nestjs/core';
import { MicroserviceOptions, Transport } from '@nestjs/microservices';
import { AppModule } from './app.module';

async function bootstrap() {
  const app = await NestFactory.createMicroservice<MicroserviceOptions>(AppModule, {
    transport: Transport.NATS,
    options: {
      servers: [process.env['NATS_URL'] ?? 'nats://localhost:4222'],
      queue: 'promotion-engine',
    },
  });
  await app.listen();
}

bootstrap().catch((err) => {
  console.error('Fatal: promotion-engine failed to start', err);
  process.exit(1);
});
