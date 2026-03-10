import { DataSource, type DataSourceOptions } from 'typeorm';
import path from 'path';

export interface DatabaseConfig {
  url: string;
  ssl?: boolean;
  logging?: boolean;
}

export function createDataSourceOptions(config: DatabaseConfig): DataSourceOptions {
  return {
    type: 'postgres',
    url: config.url,
    ssl: config.ssl ? { rejectUnauthorized: false } : false,
    logging: config.logging ?? false,
    synchronize: false,
    migrationsRun: false,
    entities: [path.join(__dirname, '..', '..', '..', 'apps', '**', 'entities', '*.entity.{ts,js}')],
    migrations: [path.join(__dirname, 'migrations', '*.{ts,js}')],
    migrationsTableName: 'migrations_history',
    poolSize: 20,
    extra: {
      min: 2,
      max: 20,
      statement_timeout: 30_000,
    },
  };
}

export function createDataSource(config: DatabaseConfig): DataSource {
  return new DataSource(createDataSourceOptions(config));
}
