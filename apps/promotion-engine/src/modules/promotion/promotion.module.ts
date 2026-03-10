import { Module } from '@nestjs/common';
import { TypeOrmModule } from '@nestjs/typeorm';
import { PromotionEntity } from './entities/promotion.entity';
import { PromotionController } from './promotion.controller';
import { PromotionService } from './promotion.service';
import { PromotionRepository } from './promotion.repository';
import { PromotionPreviewService } from './promotion-preview.service';
import { PromotionStateService } from './promotion-state.service';

@Module({
  imports: [TypeOrmModule.forFeature([PromotionEntity])],
  controllers: [PromotionController],
  providers: [
    PromotionService,
    PromotionRepository,
    PromotionPreviewService,
    PromotionStateService,
  ],
  exports: [PromotionService],
})
export class PromotionModule {}
