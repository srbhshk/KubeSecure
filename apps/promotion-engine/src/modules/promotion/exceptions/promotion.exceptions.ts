import { KubeSecureError } from '@kubesecure/shared-utils';

export class InvalidPromotionError extends KubeSecureError {
  constructor(message: string, options?: ErrorOptions) {
    super(message, 'INVALID_PROMOTION', options);
  }
}

export class PromotionBlockedError extends KubeSecureError {
  constructor(
    public readonly reason: string,
    public readonly policyId: string,
    options?: ErrorOptions,
  ) {
    super(`Promotion blocked: ${reason}`, 'PROMOTION_BLOCKED', options);
  }
}

export class PromotionStateTransitionError extends KubeSecureError {
  constructor(from: string, to: string, options?: ErrorOptions) {
    super(`Invalid state transition: ${from} → ${to}`, 'INVALID_STATE_TRANSITION', options);
  }
}
