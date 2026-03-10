import type { OrgId, Timestamps } from './common';

export interface Organization extends Timestamps {
  id: OrgId;
  name: string;
}

export interface CreateOrganizationDto {
  name: string;
}
