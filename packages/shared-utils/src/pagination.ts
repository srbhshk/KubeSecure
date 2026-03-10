import type { PaginatedResponse } from '@kubesecure/shared-types';

export interface PaginationParams {
  page?: number;
  limit?: number;
}

export function paginate<T>(
  items: T[],
  total: number,
  params: PaginationParams,
): PaginatedResponse<T> {
  const page = Math.max(1, params.page ?? 1);
  const limit = Math.min(100, Math.max(1, params.limit ?? 20));
  return { data: items, total, page, limit };
}

export function toPaginationOffset(params: PaginationParams): { skip: number; take: number } {
  const page = Math.max(1, params.page ?? 1);
  const take = Math.min(100, Math.max(1, params.limit ?? 20));
  return { skip: (page - 1) * take, take };
}
