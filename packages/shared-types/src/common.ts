/** Branded UUID types to prevent mixing IDs across domains */
export type OrgId = string & { readonly __brand: 'OrgId' };
export type UserId = string & { readonly __brand: 'UserId' };
export type ClusterId = string & { readonly __brand: 'ClusterId' };
export type EnvironmentId = string & { readonly __brand: 'EnvironmentId' };
export type PromotionId = string & { readonly __brand: 'PromotionId' };
export type PolicyId = string & { readonly __brand: 'PolicyId' };
export type GitRepoId = string & { readonly __brand: 'GitRepoId' };
export type ServiceId = string & { readonly __brand: 'ServiceId' };
export type EventId = string & { readonly __brand: 'EventId' };

/** Standard paginated response wrapper */
export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page: number;
  limit: number;
}

/** Standard error response */
export interface ErrorResponse {
  error: string;
  code: number;
  details?: Record<string, unknown>;
}

/** Standard timestamps included on all persistent entities */
export interface Timestamps {
  createdAt: string;
  updatedAt?: string;
}
