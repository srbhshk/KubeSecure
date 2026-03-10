import { Column, Index } from 'typeorm';
import { AppBaseEntity } from './base.entity';

/**
 * Base entity for all multi-tenant data.
 * All queries on subclasses MUST include org_id in the WHERE clause.
 */
export abstract class TenantBaseEntity extends AppBaseEntity {
  @Index()
  @Column({ name: 'org_id', type: 'uuid' })
  orgId!: string;
}
