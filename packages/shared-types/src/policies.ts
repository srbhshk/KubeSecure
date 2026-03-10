import type { OrgId, PolicyId, PromotionId, Timestamps } from './common';

export type PolicyType = 'sequencing' | 'cost_threshold' | 'required_labels' | 'resource_limits';
export type PolicyResult = 'pass' | 'warn' | 'block';

export interface Policy extends Timestamps {
  id: PolicyId;
  orgId: OrgId;
  name: string;
  description?: string;
  policyType: PolicyType;
  ruleJson: Record<string, unknown>;
  enabled: boolean;
}

export interface PolicyEvaluation {
  id: string;
  promotionId: PromotionId;
  policyId: PolicyId;
  result: PolicyResult;
  explanationId?: string;
  evaluatedAt: string;
}

export interface CreatePolicyDto {
  name: string;
  policyType: PolicyType;
  ruleJson: Record<string, unknown>;
  description?: string;
  enabled?: boolean;
}
