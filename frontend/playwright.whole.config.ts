import { defineConfig } from '@playwright/test'

// The complete app, with nothing stood in for (e2e/whole). It needs Go, and Chrome or Edge, both
// for the panes and to show the page in. frontend/dist has to be built first.
export default defineConfig({
  testDir: 'e2e/whole',
  workers: 1, // Each has two browsers of its own.
  timeout: 180_000,
  expect: { timeout: 20_000 },
  forbidOnly: !!process.env.CI,
  reporter: process.env.CI ? 'github' : 'list',
  use: {
    channel: process.platform === 'win32' ? 'msedge' : 'chrome',
    viewport: { width: 1700, height: 900 },
    trace: 'retain-on-failure',
  },
})
