import {
  type ExceptionFilter,
  Catch,
  type ArgumentsHost,
  HttpException,
  HttpStatus,
  Logger,
} from '@nestjs/common';
import type { Request, Response } from 'express';
import { KubeSecureError, NotFoundError, ForbiddenError, ValidationError } from '@kubesecure/shared-utils';

@Catch()
export class GlobalExceptionFilter implements ExceptionFilter {
  private readonly logger = new Logger(GlobalExceptionFilter.name);

  catch(exception: unknown, host: ArgumentsHost): void {
    const ctx = host.switchToHttp();
    const response = ctx.getResponse<Response>();
    const request = ctx.getRequest<Request>();

    const { status, body } = this.resolveException(exception);

    this.logger.error(`[${request.method}] ${request.url} → ${status}`, {
      error: body.error,
      ...(exception instanceof Error && { stack: exception.stack }),
    });

    response.status(status).json(body);
  }

  private resolveException(exception: unknown): {
    status: number;
    body: { error: string; code: number; details?: unknown };
  } {
    if (exception instanceof HttpException) {
      const status = exception.getStatus();
      const response = exception.getResponse();
      const message =
        typeof response === 'string' ? response : (response as { message?: string }).message ?? 'Error';
      return { status, body: { error: Array.isArray(message) ? message.join(', ') : message, code: status } };
    }

    if (exception instanceof NotFoundError) {
      return { status: 404, body: { error: exception.message, code: 404 } };
    }
    if (exception instanceof ForbiddenError) {
      return { status: 403, body: { error: exception.message, code: 403 } };
    }
    if (exception instanceof ValidationError) {
      return { status: 400, body: { error: exception.message, code: 400, details: exception.details } };
    }
    if (exception instanceof KubeSecureError) {
      return { status: 422, body: { error: exception.message, code: 422 } };
    }

    this.logger.error('Unhandled exception', exception);
    return { status: HttpStatus.INTERNAL_SERVER_ERROR, body: { error: 'Internal server error', code: 500 } };
  }
}
