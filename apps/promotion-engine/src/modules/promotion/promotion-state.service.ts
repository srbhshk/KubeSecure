import { Injectable, Logger } from '@nestjs/common';
import type { PromotionState } from '@kubesecure/shared-types';
import { PromotionStateTransitionError } from './exceptions/promotion.exceptions';

type TransitionMap = Record<PromotionState, PromotionState[]>;

const ALLOWED_TRANSITIONS: TransitionMap = {
  preview: ['pr_created', 'canceled', 'blocked'],
  pr_created: ['pr_merged', 'canceled', 'failed'],
  pr_merged: ['deployed', 'failed'],
  deployed: [],
  blocked: ['preview'],
  failed: ['preview'],
  canceled: [],
};

@Injectable()
export class PromotionStateService {
  private readonly logger = new Logger(PromotionStateService.name);

  validateTransition(from: PromotionState, to: PromotionState): void {
    const allowed = ALLOWED_TRANSITIONS[from];
    if (!allowed.includes(to)) {
      throw new PromotionStateTransitionError(from, to);
    }
    this.logger.log(`State transition validated: ${from} → ${to}`);
  }

  canTransition(from: PromotionState, to: PromotionState): boolean {
    return ALLOWED_TRANSITIONS[from].includes(to);
  }
}
