import { Module } from '@nestjs/common';
import { ConfigModule } from '@nestjs/config';
import { ThrottlerModule } from '@nestjs/throttler';
import Joi from 'joi';
import { AuthModule } from './modules/auth/auth.module';
import { HealthModule } from './modules/health/health.module';
import { appConfig } from './config/app.config';

@Module({
  imports: [
    ConfigModule.forRoot({
      isGlobal: true,
      load: [appConfig],
      validationSchema: Joi.object({
        NODE_ENV: Joi.string().valid('development', 'production', 'test').default('development'),
        PORT: Joi.number().default(3000),
        DATABASE_URL: Joi.string().required(),
        JWT_SECRET: Joi.string().min(32).required(),
        JWT_EXPIRY: Joi.string().default('1h'),
        AGENT_JWT_EXPIRY: Joi.string().default('15m'),
        NATS_URL: Joi.string().required(),
        REDIS_URL: Joi.string().required(),
        CORS_ORIGIN: Joi.string().default('*'),
        GITHUB_CLIENT_ID: Joi.string().required(),
        GITHUB_CLIENT_SECRET: Joi.string().required(),
        GITLAB_CLIENT_ID: Joi.string(),
        GITLAB_CLIENT_SECRET: Joi.string(),
      }),
    }),
    ThrottlerModule.forRoot([{ ttl: 60_000, limit: 500 }]),
    AuthModule,
    HealthModule,
  ],
})
export class AppModule {}
