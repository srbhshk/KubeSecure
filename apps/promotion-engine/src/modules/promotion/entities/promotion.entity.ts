import { Entity, Column, Index } from 'typeorm';
import { TenantBaseEntity } from '@kubesecure/db-client';
import type { PromotionState } from '@kubesecure/shared-types';

@Entity('promotions')
export class PromotionEntity extends TenantBaseEntity {
  @Index()
  @Column({ name: 'initiated_by_user_id', type: 'uuid' })
  initiatedByUserId!: string;

  @Index()
  @Column({ name: 'source_env_id', type: 'uuid' })
  sourceEnvId!: string;

  @Index()
  @Column({ name: 'target_env_id', type: 'uuid' })
  targetEnvId!: string;

  @Column({
    type: 'enum',
    enum: ['preview', 'pr_created', 'pr_merged', 'deployed', 'blocked', 'failed', 'canceled'],
    default: 'preview',
  })
  state!: PromotionState;

  @Column({ name: 'pr_url', type: 'varchar', length: 512, nullable: true })
  prUrl?: string;

  @Column({ name: 'blocked_reason', type: 'text', nullable: true })
  blockedReason?: string;
}
