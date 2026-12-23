import { defineConfig, devices } from "@playwright/test";

const widths = { phone: 390, tablet: 1024, desktop: 1440 };
const browsers = { chromium: devices["Desktop Chrome"], webkit: devices["Desktop Safari"] };

export default defineConfig({
  testDir: "tests",
  fullyParallel: true,
  forbidOnly: true,
  retries: 0,
  reporter: "list",
  projects: Object.entries(browsers).flatMap(([browser, device]) =>
    Object.entries(widths).map(([name, width]) => ({ name: `${browser}-${name}`, use: { ...device, viewport: { width, height: 844 } } })),
  ),
  webServer: ["platform", "business"].map((app, i) => ({
    command: `npm run dev -w @fnb/${app}`,
    url: `http://localhost:${5173 + i}`,
    reuseExistingServer: !process.env.CI,
  })),
});
