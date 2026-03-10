/** Base domain error — all KubeSecure domain errors extend this */
export class KubeSecureError extends Error {
  constructor(
    message: string,
    public readonly code: string,
    options?: ErrorOptions,
  ) {
    super(message, options);
    this.name = this.constructor.name;
    Error.captureStackTrace(this, this.constructor);
  }
}

export class NotFoundError extends KubeSecureError {
  constructor(resource: string, id: string, options?: ErrorOptions) {
    super(`${resource} with id '${id}' not found`, 'NOT_FOUND', options);
  }
}

export class ForbiddenError extends KubeSecureError {
  constructor(message = 'Insufficient permissions', options?: ErrorOptions) {
    super(message, 'FORBIDDEN', options);
  }
}

export class ValidationError extends KubeSecureError {
  constructor(
    message: string,
    public readonly details?: Record<string, string>,
    options?: ErrorOptions,
  ) {
    super(message, 'VALIDATION_ERROR', options);
  }
}

export class ConflictError extends KubeSecureError {
  constructor(message: string, options?: ErrorOptions) {
    super(message, 'CONFLICT', options);
  }
}
