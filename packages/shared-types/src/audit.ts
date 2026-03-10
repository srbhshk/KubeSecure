import type { OrgId, UserId, EventId } from './common';

export interface AuditEvent {
  id: EventId;
  orgId: OrgId;
  userId?: UserId;
  eventType: string;
  entityType: string;
  entityId: string;
  payloadJson: Record<string, unknown>;
  createdAt: string;
}

export interface CreateAuditEventDto {
  orgId: OrgId;
  userId?: UserId;
  eventType: string;
  entityType: string;
  entityId: string;
  payloadJson: Record<string, unknown>;
}
