import { Injectable, UnauthorizedException } from '@nestjs/common';
import { PassportStrategy } from '@nestjs/passport';
import { ExtractJwt, Strategy } from 'passport-jwt';
import { ConfigService } from '@nestjs/config';
import type { AuthenticatedUser } from '@kubesecure/shared-types';

interface JwtPayload {
  sub: string;
  orgId: string;
  email: string;
  role: string;
}

@Injectable()
export class JwtStrategy extends PassportStrategy(Strategy) {
  constructor(config: ConfigService) {
    super({
      jwtFromRequest: ExtractJwt.fromAuthHeaderAsBearerToken(),
      ignoreExpiration: false,
      secretOrKey: config.getOrThrow<string>('JWT_SECRET'),
    });
  }

  validate(payload: JwtPayload): AuthenticatedUser {
    if (!payload.sub || !payload.orgId) {
      throw new UnauthorizedException('Invalid token payload');
    }
    return {
      id: payload.sub as AuthenticatedUser['id'],
      orgId: payload.orgId as AuthenticatedUser['orgId'],
      email: payload.email,
      role: payload.role as AuthenticatedUser['role'],
    };
  }
}
