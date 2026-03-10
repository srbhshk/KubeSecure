export interface RetryOptions {
  maxAttempts: number;
  initialDelayMs: number;
  maxDelayMs: number;
  jitterFactor?: number;
  shouldRetry?: (error: unknown) => boolean;
}

const DEFAULT_OPTIONS: RetryOptions = {
  maxAttempts: 5,
  initialDelayMs: 1000,
  maxDelayMs: 30_000,
  jitterFactor: 0.2,
};

export async function withRetry<T>(
  fn: () => Promise<T>,
  options: Partial<RetryOptions> = {},
): Promise<T> {
  const opts = { ...DEFAULT_OPTIONS, ...options };
  let attempt = 0;

  while (attempt < opts.maxAttempts) {
    try {
      return await fn();
    } catch (error) {
      attempt++;
      const shouldRetry = opts.shouldRetry?.(error) ?? true;

      if (!shouldRetry || attempt >= opts.maxAttempts) {
        throw error;
      }

      const exponentialDelay = opts.initialDelayMs * Math.pow(2, attempt - 1);
      const cappedDelay = Math.min(exponentialDelay, opts.maxDelayMs);
      const jitter = opts.jitterFactor ? cappedDelay * opts.jitterFactor * Math.random() : 0;
      await sleep(cappedDelay + jitter);
    }
  }

  throw new Error('Retry loop exited unexpectedly');
}

function sleep(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}
