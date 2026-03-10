import { Injectable, Logger } from '@nestjs/common';
import type {
  EnvironmentId,
  PreviewPromotionDto,
  PreviewPromotionResponse,
  PromotionChange,
} from '@kubesecure/shared-types';
import { InvalidPromotionError } from './exceptions/promotion.exceptions';

@Injectable()
export class PromotionPreviewService {
  private readonly logger = new Logger(PromotionPreviewService.name);

  async computePreview(dto: PreviewPromotionDto): Promise<PreviewPromotionResponse> {
    this.validateEnvironments(dto.sourceEnvId, dto.targetEnvId);

    this.logger.log(`Computing preview: ${dto.sourceEnvId} → ${dto.targetEnvId}`);

    const diff = await this.computeDiff(dto.sourceEnvId, dto.targetEnvId);

    return {
      diff,
      estimatedCostDelta: 0,
      costConfidence: 'low',
      policyResults: [],
    };
  }

  private validateEnvironments(sourceEnvId: EnvironmentId, targetEnvId: EnvironmentId): void {
    if (sourceEnvId === targetEnvId) {
      throw new InvalidPromotionError('Source and target environments must be different');
    }
  }

  private async computeDiff(
    _sourceEnvId: EnvironmentId,
    _targetEnvId: EnvironmentId,
  ): Promise<PromotionChange[]> {
    // TODO: integrate with desired_state_snapshots via gitops-orchestrator
    return [];
  }
}
