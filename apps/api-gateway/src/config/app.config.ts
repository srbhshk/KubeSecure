import { registerAs } from '@nestjs/config';

export const appConfig = registerAs('app', () => ({
  env: process.env['NODE_ENV'] ?? 'development',
  port: parseInt(process.env['PORT'] ?? '3000', 10),
  jwtSecret: process.env['JWT_SECRET'],
  jwtExpiry: process.env['JWT_EXPIRY'] ?? '1h',
  agentJwtExpiry: process.env['AGENT_JWT_EXPIRY'] ?? '15m',
  natsUrl: process.env['NATS_URL'],
  redisUrl: process.env['REDIS_URL'],
  corsOrigin: process.env['CORS_ORIGIN'] ?? '*',
}));
