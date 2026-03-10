import type { EnvironmentId, ClusterId, PromotionId } from './common';

export type CostConfidence = 'low' | 'medium' | 'high';

export interface CostSnapshot {
  id: string;
  environmentId: EnvironmentId;
  clusterId: ClusterId;
  capturedAt: string;
  costByNamespaceJson: Record<string, NamespaceCost>;
  totalCost: number;
  cpuRequested?: number;
  cpuUsed?: number;
  memoryRequested?: number;
  memoryUsed?: number;
}

export interface NamespaceCost {
  cpu: number;
  memory: number;
  cost: number;
}

export interface PromotionCostImpact {
  id: string;
  promotionId: PromotionId;
  estimatedMonthlyDelta: number;
  confidence: CostConfidence;
  detailsJson: Record<string, unknown>;
  evaluatedAt: string;
}

export interface IdleWorkload {
  namespace: string;
  resourceType: string;
  resourceName: string;
  cpuUtilization: number;
  memoryUtilization: number;
  estimatedWaste: number;
}
