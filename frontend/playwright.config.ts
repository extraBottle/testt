import {defineConfig, devices} from '@playwright/test';

export default defineConfig({
  testDir: './e2e',
  timeout: 45_000,
  expect: {
    timeout: 8_000
  },
  use: {
    baseURL: 'http://127.0.0.1:3100',
    trace: 'on-first-retry'
  },
  webServer: [
    {
      command:
        'PORT=18080 ALLOWED_ORIGINS=http://127.0.0.1:3100,http://localhost:3100 PROFILE_STORAGE_DIR=/private/tmp/home-hub-e2e-profiles go run ./cmd/server',
      cwd: '../backend',
      port: 18080,
      reuseExistingServer: !process.env.CI
    },
    {
      command: 'npm run dev -- --host 127.0.0.1 --port 3100',
      port: 3100,
      reuseExistingServer: !process.env.CI
    }
  ],
  projects: [
    {
      name: 'chromium-tv',
      use: {
        ...devices['Desktop Chrome'],
        viewport: {width: 1280, height: 720}
      }
    }
  ]
});
