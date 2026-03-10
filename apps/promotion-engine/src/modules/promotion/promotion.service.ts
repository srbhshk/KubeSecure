import { Injectable, Logger } from '@nestjs/common';
import type {
  AuthenticatedUser,
  CreatePromotionDto,
  PreviewPromotionDto,
  PreviewPromotionResponse,
  OrgId,
  PromotionId,
} from '@kubesecure/shared-types';
import { NotFoundError } from '@kubesecure/shared-utils';
import { PromotionRepository } from './promotion.repository';
import { PromotionPreviewService } from './promotion-preview.service';
import { PromotionStateService } from './promotion-state.service';
import type { PromotionEntity } from './entities/promotion.entity';

@Injectable()
export class PromotionService {
  private readonly logger = new Logger(PromotionService.name);

  constructor(
    private readonly promotionRepository: PromotionRepository,
    private readonly previewService: PromotionPreviewService,
    private readonly stateService: PromotionStateService,
  ) {}

  async preview(dto: PreviewPromotionDto, _user: AuthenticatedUser): Promise<PreviewPromotionResponse> {
    return this.previewService.computePreview(dto);
  }

  async create(dto: CreatePromotionDto, user: AuthenticatedUser): Promise<PromotionEntity> {
    this.logger.log(`Creating promotion for org ${dto.orgId}`);
    const promotion = await this.promotionRepository.create({
      orgId: dto.orgId,
      initiatedByUserId: user.id,
      sourceEnvId: dto.sourceEnvId,
      targetEnvId: dto.targetEnvId,
      state: 'preview',
    });
    return promotion;
  }

  async findByOrg(orgId: OrgId): Promise<PromotionEntity[]> {
    return this.promotionRepository.findByOrg(orgId);
  }

  async findById(id: PromotionId, orgId: OrgId): Promise<PromotionEntity> {
    const promotion = await this.promotionRepository.findById(id, orgId);
    if (!promotion) throw new NotFoundError('Promotion', id);
    return promotion;
  }

  async cancel(id: PromotionId, orgId: OrgId): Promise<PromotionEntity> {
    const promotion = await this.findById(id, orgId);
    this.stateService.validateTransition(promotion.state, 'canceled');
    await this.promotionRepository.updateState(id, orgId, 'canceled');
    return { ...promotion, state: 'canceled' };
  }
}
