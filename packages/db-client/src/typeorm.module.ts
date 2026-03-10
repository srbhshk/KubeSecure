import { Module, type DynamicModule } from '@nestjs/common';
import { TypeOrmModule } from '@nestjs/typeorm';
import { ConfigService } from '@nestjs/config';
import { createDataSourceOptions } from './data-source.factory';

@Module({})
export class KubeSecureTypeOrmModule {
  static forRootAsync(): DynamicModule {
    return TypeOrmModule.forRootAsync({
      useFactory: (config: ConfigService) =>
        createDataSourceOptions({
          url: config.getOrThrow<string>('DATABASE_URL'),
          ssl: config.get<boolean>('DATABASE_SSL', false),
          logging: config.get<boolean>('DATABASE_LOGGING', false),
        }),
      inject: [ConfigService],
    });
  }
}
