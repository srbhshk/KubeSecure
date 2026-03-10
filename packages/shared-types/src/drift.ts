import type { OrgId, ClusterId, EnvironmentId } from './common';

export interface DriftReport {
  id: string;
  orgId: OrgId;
  environmentId: EnvironmentId;
  clusterId: ClusterId;
  desiredStateSnapshotId: string;
  observedStateSnapshotId: string;
  diffJson: DriftDiff;
  detectedAt: string;
}

export interface DriftDiff {
  added: DriftResource[];
  removed: DriftResource[];
  modified: DriftResourceChange[];
}

export interface DriftResource {
  apiVersion: string;
  kind: string;
  name: string;
  namespace?: string;
}

export interface DriftResourceChange extends DriftResource {
  changes: Array<{
    path: string;
    desired: unknown;
    observed: unknown;
  }>;
}

export interface ObservedStatePayload {
  clusterId: ClusterId;
  capturedAt: string;
  stateJson: Record<string, unknown>;
}
