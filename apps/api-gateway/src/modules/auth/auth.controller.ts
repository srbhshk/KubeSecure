import { Controller, Get, Query, Redirect } from '@nestjs/common';
import { ApiOperation, ApiTags } from '@nestjs/swagger';

@ApiTags('auth')
@Controller('auth')
export class AuthController {
  @Get('github')
  @ApiOperation({ summary: 'Initiate GitHub OAuth2 flow' })
  @Redirect()
  initiateGitHubOAuth(@Query('orgId') _orgId: string): { url: string } {
    // OAuth redirect handled by passport-github2 strategy (to be added)
    return { url: '/api/v1/auth/github/callback' };
  }

  @Get('gitlab')
  @ApiOperation({ summary: 'Initiate GitLab OAuth2 flow' })
  @Redirect()
  initiateGitLabOAuth(@Query('orgId') _orgId: string): { url: string } {
    return { url: '/api/v1/auth/gitlab/callback' };
  }
}
