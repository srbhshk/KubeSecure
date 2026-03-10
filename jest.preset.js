/** @type {import('jest').Config} */
const config = {
  testEnvironment: 'node',
  transform: {
    '^.+\\.(t|j)sx?$': ['@swc/jest', {
      jsc: {
        target: 'es2022',
        parser: { syntax: 'typescript', decorators: true },
        transform: { legacyDecorator: true, decoratorMetadata: true },
      },
    }],
  },
  moduleNameMapper: {
    '^@kubesecure/shared-types$': '<rootDir>/../../packages/shared-types/src/index.ts',
    '^@kubesecure/shared-utils$': '<rootDir>/../../packages/shared-utils/src/index.ts',
    '^@kubesecure/db-client$': '<rootDir>/../../packages/db-client/src/index.ts',
    '^@kubesecure/api-contracts$': '<rootDir>/../../packages/api-contracts/src/index.ts',
  },
  collectCoverageFrom: [
    'src/**/*.ts',
    '!src/**/*.spec.ts',
    '!src/**/*.test.ts',
    '!src/**/index.ts',
    '!src/main.ts',
  ],
  coverageThresholds: {
    global: {
      branches: 80,
      functions: 80,
      lines: 80,
      statements: 80,
    },
  },
  coverageReporters: ['text', 'lcov', 'html'],
};

module.exports = config;
