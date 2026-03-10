# DB Client — `@kubesecure/db-client`

> Shared TypeORM configuration, base entity classes, migration infrastructure, and NestJS module integration. All database access in KubeSecure goes through patterns established here.

**Type:** Shared Package  
**Used by:** All NestJS backend services  
**Part of:** [KubeSecure Monorepo](../../README.md)

---

## What's Included

| Export | Description |
|--------|-------------|
| `AppBaseEntity` | Base TypeORM entity — provides `id` (UUID), `createdAt`, `updatedAt` |
| `TenantBaseEntity` | Extends `AppBaseEntity` — adds `orgId` for multi-tenant data isolation |
| `createDataSource()` | Factory function to create a configured TypeORM `DataSource` |
| `createDataSourceOptions()` | Returns `DataSourceOptions` for custom DataSource setup |
| `KubeSecureTypeOrmModule` | NestJS module — use `KubeSecureTypeOrmModule.forRootAsync()` in app modules |

---

## Base Entities

### `AppBaseEntity`

Use for non-tenant-specific data (e.g., global configs, agent tokens):

```typescript
import { Entity, Column } from 'typeorm';
import { AppBaseEntity } from '@kubesecure/db-client';

@Entity('agent_tokens')
export class AgentTokenEntity extends AppBaseEntity {
  @Column({ name: 'cluster_id', type: 'uuid' })
  clusterId!: string;

  @Column({ name: 'token_hash', type: 'varchar', length: 255 })
  tokenHash!: string;

  @Column({ name: 'expires_at' })
  expiresAt!: Date;
}
```

### `TenantBaseEntity`

Use for all org-scoped data. **Every query on a subclass entity MUST include `orgId` in the WHERE clause:**

```typescript
import { Entity, Column } from 'typeorm';
import { TenantBaseEntity } from '@kubesecure/db-client';

@Entity('environments')
export class EnvironmentEntity extends TenantBaseEntity {
  @Column({ type: 'varchar', length: 255 })
  name!: string;

  @Column({ type: 'enum', enum: ['low', 'medium', 'high'] })
  criticality!: string;
}
```

---

## NestJS Integration

In each NestJS service's root module:

```typescript
import { Module } from '@nestjs/common';
import { KubeSecureTypeOrmModule } from '@kubesecure/db-client';

@Module({
  imports: [
    KubeSecureTypeOrmModule.forRootAsync(),   // Reads DATABASE_URL from ConfigService
    // ... other modules
  ],
})
export class AppModule {}
```

Requires `DATABASE_URL` to be available via `@nestjs/config`.

---

## Database Migrations

All schema changes **must** be applied via migrations — `synchronize: true` is **never** used in production.

### Migration file location

```
packages/db-client/src/migrations/
  YYYYMMDDHHMMSS-<describe-change>.ts
```

### Create a new migration

```bash
cd packages/db-client

# Generate a migration from entity diff (development only)
pnpm typeorm migration:generate src/migrations/AddPromotionPrUrl \
  -d src/data-source.factory.ts

# Create an empty migration
pnpm typeorm migration:create src/migrations/AddCostSnapshotIndex
```

### Migration template

```typescript
import type { MigrationInterface, QueryRunner } from 'typeorm';

export class AddPromotionPrUrl1709000000000 implements MigrationInterface {
  async up(queryRunner: QueryRunner): Promise<void> {
    await queryRunner.query(
      `ALTER TABLE promotions ADD COLUMN pr_url VARCHAR(512)`,
    );
    await queryRunner.query(
      `CREATE INDEX idx_promotions_org_id ON promotions(org_id)`,
    );
  }

  async down(queryRunner: QueryRunner): Promise<void> {
    await queryRunner.query(`DROP INDEX IF EXISTS idx_promotions_org_id`);
    await queryRunner.query(`ALTER TABLE promotions DROP COLUMN pr_url`);
  }
}
```

### Run migrations

```bash
# Apply all pending migrations
pnpm nx run db-client:migrate

# Or directly with TypeORM CLI:
pnpm typeorm migration:run -d src/data-source.factory.ts

# Rollback last migration
pnpm typeorm migration:revert -d src/data-source.factory.ts

# Show migration status
pnpm typeorm migration:show -d src/data-source.factory.ts
```

### Migrations in CI/CD

Migrations run automatically in the CD pipeline before deploying new service versions:

```yaml
# .github/workflows/cd.yml
- name: Run database migrations
  run: |
    cd packages/db-client
    pnpm typeorm migration:run -d src/data-source.factory.ts
  env:
    DATABASE_URL: ${{ secrets.DATABASE_URL }}
```

---

## Connection Configuration

| Option | Value | Rationale |
|--------|-------|-----------|
| `synchronize` | `false` | Never auto-sync in production |
| `poolSize` | `20` | Shared across instances |
| `min` (pool) | `2` | Keep connections warm |
| `statement_timeout` | `30s` (API), `5min` (jobs) | Prevent runaway queries |
| `migrationsTableName` | `migrations_history` | Tracks applied migrations |

---

## Multi-Tenancy Pattern

All repository methods on tenant-scoped entities must filter by `org_id`:

```typescript
@Injectable()
export class EnvironmentRepository {
  constructor(
    @InjectRepository(EnvironmentEntity)
    private readonly repo: Repository<EnvironmentEntity>,
  ) {}

  // ✅ Always include orgId
  async findByOrg(orgId: string): Promise<EnvironmentEntity[]> {
    return this.repo.find({ where: { orgId } });
  }

  // ✅ Scoped find-by-ID prevents cross-org data leakage
  async findById(id: string, orgId: string): Promise<EnvironmentEntity | null> {
    return this.repo.findOne({ where: { id, orgId } });
  }

  // ❌ NEVER: this.repo.find() — missing org_id scope
}
```

---

## Development

```bash
# Type-check
pnpm nx run db-client:typecheck

# Run migration tests
pnpm nx run db-client:test
# Requires: DATABASE_URL pointing to a test PostgreSQL database
```
