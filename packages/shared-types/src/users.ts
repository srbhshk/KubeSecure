import type { OrgId, UserId, Timestamps } from './common';

export type UserRole = 'admin' | 'member' | 'viewer';
export type AuthProvider = 'github' | 'gitlab';

export interface User extends Timestamps {
  id: UserId;
  orgId: OrgId;
  email: string;
  name: string;
  role: UserRole;
  authProvider: AuthProvider;
  providerId: string;
}

export interface AuthenticatedUser {
  id: UserId;
  orgId: OrgId;
  email: string;
  role: UserRole;
}

export interface InviteUserDto {
  email: string;
  role: UserRole;
}
