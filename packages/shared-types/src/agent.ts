import type { ClusterId } from './common';

export interface AgentHeartbeatDto {
  clusterId: ClusterId;
  agentVersion: string;
  timestamp: string;
}

export interface AgentMetricsDto {
  clusterId: ClusterId;
  metricsJson: Record<string, unknown>;
}

export interface AgentInstruction {
  id: string;
  type: 'verify_promotion' | 'refresh_state';
  payload: Record<string, unknown>;
  issuedAt: string;
}

export interface AgentTokenPayload {
  clusterId: ClusterId;
  orgId: string;
  iat: number;
  exp: number;
}
