import { defineConfig, devices } from '@playwright/test'

const fullStack = !!process.env.E2E_FULL_STACK
// Other ports let E2E run beside a `make api` / preview already in use.
const webPort = process.env.E2E_WEB_PORT ?? '4173'
const apiPort = process.env.E2E_API_PORT ?? '8080'

export default defineConfig({
  testDir: './e2e',
  testMatch: '**/*.e2e.ts',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  reporter: process.env.CI ? 'github' : 'list',
  use: {
    baseURL: `http://localhost:${webPort}`,
    trace: 'on-first-retry',
    // The app picks its language from the browser; E2E selectors are Uzbek.
    locale: 'uz-UZ',
  },
  projects: [
    { name: 'desktop', use: { ...devices['Desktop Chrome'] }, testIgnore: fullStack ? undefined : /(auth|listings|matching|claims|rewards|messaging|moderation)\.e2e\.ts/ },
    { name: 'mobile', use: { ...devices['Pixel 7'] }, testIgnore: /(auth|listings|matching|claims|rewards|messaging|moderation)\.e2e\.ts/ },
  ],
  webServer: [
    {
      command: `VITE_API_URL=http://localhost:${apiPort} npm run build && npm run preview -- --port ${webPort} --strictPort`,
      url: `http://localhost:${webPort}`,
      reuseExistingServer: !process.env.CI,
      timeout: 120_000,
    },
    // E2E_FULL_STACK=1 also starts the Go API (needs `make up` first).
    ...(fullStack
      ? [
          {
            command: 'make -C .. api-e2e',
            url: `http://localhost:${apiPort}/readyz`,
            // Never reuse a `make api` that may be wired to a real SMTP server.
            reuseExistingServer: false,
            timeout: 180_000,
          },
        ]
      : []),
  ],
})
