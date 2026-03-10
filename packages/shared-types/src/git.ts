import type { OrgId, GitRepoId, UserId } from './common';

export type GitProvider = 'github' | 'gitlab';

export interface GitRepository {
  id: GitRepoId;
  orgId: OrgId;
  provider: GitProvider;
  repoName: string;
  repoUrl: string;
  connectedByUserId: UserId;
  connectedAt: string;
}

export interface ConnectGitRepoDto {
  orgId: OrgId;
  provider: GitProvider;
  repoName: string;
  repoUrl: string;
  oauthToken: string;
}

export interface DesiredStateSnapshot {
  id: string;
  gitRepoId: GitRepoId;
  commitSha: string;
  branch: string;
  capturedAt: string;
  manifestJson: Record<string, unknown>;
}
