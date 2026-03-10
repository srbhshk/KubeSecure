import { Injectable } from '@nestjs/common';
import { InjectRepository } from '@nestjs/typeorm';
import { Repository } from 'typeorm';
import type { OrgId, EnvironmentId, PromotionId, PromotionState } from '@kubesecure/shared-types';
import { PromotionEntity } from './entities/promotion.entity';

interface PromotionFilters {
  state?: PromotionState;
  sourceEnvId?: EnvironmentId;
  targetEnvId?: EnvironmentId;
}

@Injectable()
export class PromotionRepository {
  constructor(
    @InjectRepository(PromotionEntity)
    private readonly repo: Repository<PromotionEntity>,
  ) {}

  async create(data: Omit<PromotionEntity, 'id' | 'createdAt' | 'updatedAt'>): Promise<PromotionEntity> {
    const entity = this.repo.create(data);
    return this.repo.save(entity);
  }

  async findByOrg(orgId: OrgId, filters: PromotionFilters = {}): Promise<PromotionEntity[]> {
    return this.repo.find({ where: { orgId, ...filters }, order: { createdAt: 'DESC' } });
  }

  async findById(id: PromotionId, orgId: OrgId): Promise<PromotionEntity | null> {
    return this.repo.findOne({ where: { id, orgId } });
  }

  async updateState(
    id: PromotionId,
    orgId: OrgId,
    state: PromotionState,
    extra?: Pick<PromotionEntity, 'prUrl' | 'blockedReason'>,
  ): Promise<void> {
    await this.repo.update({ id, orgId }, { state, ...extra });
  }
}
