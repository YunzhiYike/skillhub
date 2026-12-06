import { defineConfig } from '@playwright/test';
export default defineConfig({
  testDir: './tests', workers: 1, timeout: 45000,
  use: { baseURL: process.env.SKILLHUB_UI_URL || 'http://127.0.0.1:5173', viewport: { width: 1586, height: 992 }, colorScheme: 'light', launchOptions: process.env.SKILLHUB_CHROME ? { executablePath: process.env.SKILLHUB_CHROME } : { channel: 'chrome' }, screenshot: 'only-on-failure', trace: 'retain-on-failure' },
  reporter: 'list',
});
