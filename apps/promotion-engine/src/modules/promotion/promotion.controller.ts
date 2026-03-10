import { Controller } from '@nestjs/common';
import { MessagePattern, Payload } from '@nestjs/microservices';
import type {
  AuthenticatedUser,
  CreatePromotionDto,
  PreviewPromotionDto,
  OrgId,
  PromotionId,
} from '@kubesecure/shared-types';
import { PromotionService } from './promotion.service';

@Controller()
export class PromotionController {
  constructor(private readonly promotionService: PromotionService) {}

  @MessagePattern({ cmd: 'promotion.preview' })
  preview(@Payload() data: { dto: PreviewPromotionDto; user: AuthenticatedUser }) {
    return this.promotionService.preview(data.dto, data.user);
  }

  @MessagePattern({ cmd: 'promotion.create' })
  create(@Payload() data: { dto: CreatePromotionDto; user: AuthenticatedUser }) {
    return this.promotionService.create(data.dto, data.user);
  }

  @MessagePattern({ cmd: 'promotion.list' })
  list(@Payload() data: { orgId: OrgId }) {
    return this.promotionService.findByOrg(data.orgId);
  }

  @MessagePattern({ cmd: 'promotion.get' })
  get(@Payload() data: { id: PromotionId; orgId: OrgId }) {
    return this.promotionService.findById(data.id, data.orgId);
  }

  @MessagePattern({ cmd: 'promotion.cancel' })
  cancel(@Payload() data: { id: PromotionId; orgId: OrgId }) {
    return this.promotionService.cancel(data.id, data.orgId);
  }
}
