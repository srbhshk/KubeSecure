import type { OrgId, ClusterId, EnvironmentId, Timestamps } from './common';

export type AgentStatus = 'online' | 'offline' | 'degraded';

export interface Cluster extends Timestamps {
  id: ClusterId;
  orgId: OrgId;
  environmentId: EnvironmentId;
  name: string;
  kubeVersion?: string;
  agentStatus: AgentStatus;
  lastHeartbeatAt?: string;
}

export interface RegisterClusterDto {
  orgId: OrgId;
  environmentId: EnvironmentId;
  name: string;
  kubeVersion?: string;
}
