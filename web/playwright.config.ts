import { defineConfig } from '@playwright/test';

// The server and its disposable PostgreSQL are started by the caller
// (scripts/e2e.sh locally, or the CI workflow). Tests share one database and
// therefore run serially.
export default defineConfig({
  testDir: './e2e',
  timeout: 60_000,
  expect: { timeout: 10_000 },
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: [['list']],
  use: {
    baseURL: process.env.E2E_BASE_URL ?? 'http://127.0.0.1:18080',
    locale: 'pt-BR',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
});
