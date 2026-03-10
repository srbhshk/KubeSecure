import type { OrgId, UserId, EnvironmentId, PromotionId, Timestamps } from './common';

export type PromotionState =
  | 'preview'
  | 'pr_created'
  | 'pr_merged'
  | 'deployed'
  | 'blocked'
  | 'failed'
  | 'canceled';

export type ResourceChangeType = 'added' | 'removed' | 'modified';

export interface PromotionChange {
  id: string;
  promotionId: PromotionId;
  resourceType: string;
  resourceName: string;
  changeType: ResourceChangeType;
  diffJson: Record<string, unknown>;
}

export interface Promotion extends Timestamps {
  id: PromotionId;
  orgId: OrgId;
  initiatedByUserId: UserId;
  sourceEnvId: EnvironmentId;
  targetEnvId: EnvironmentId;
  state: PromotionState;
  prUrl?: string;
  blockedReason?: string;
}

export interface CreatePromotionDto {
  orgId: OrgId;
  sourceEnvId: EnvironmentId;
  targetEnvId: EnvironmentId;
}

export interface PreviewPromotionDto {
  orgId: OrgId;
  sourceEnvId: EnvironmentId;
  targetEnvId: EnvironmentId;
  services?: string[];
}

export interface PreviewPromotionResponse {
  diff: PromotionChange[];
  estimatedCostDelta: number;
  costConfidence: 'low' | 'medium' | 'high';
  policyResults: PolicyEvaluationResult[];
}

export interface PolicyEvaluationResult {
  policyId: string;
  policyName: string;
  result: 'pass' | 'warn' | 'block';
  explanationId?: string;
}
