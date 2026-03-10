import { Injectable } from '@nestjs/common';
import { JwtService } from '@nestjs/jwt';
import type { AuthenticatedUser } from '@kubesecure/shared-types';

@Injectable()
export class AuthService {
  constructor(private readonly jwtService: JwtService) {}

  generateToken(user: AuthenticatedUser): string {
    return this.jwtService.sign({
      sub: user.id,
      orgId: user.orgId,
      email: user.email,
      role: user.role,
    });
  }

  verifyToken(token: string): AuthenticatedUser {
    const payload = this.jwtService.verify<{
      sub: string;
      orgId: string;
      email: string;
      role: string;
    }>(token);
    return {
      id: payload.sub as AuthenticatedUser['id'],
      orgId: payload.orgId as AuthenticatedUser['orgId'],
      email: payload.email,
      role: payload.role as AuthenticatedUser['role'],
    };
  }
}
