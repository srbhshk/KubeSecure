import type { OrgId, EnvironmentId, Timestamps } from './common';

export type EnvironmentCriticality = 'low' | 'medium' | 'high';

export interface Environment extends Timestamps {
  id: EnvironmentId;
  orgId: OrgId;
  name: string;
  criticality: EnvironmentCriticality;
  description?: string;
}

export interface CreateEnvironmentDto {
  orgId: OrgId;
  name: string;
  criticality: EnvironmentCriticality;
  description?: string;
}
