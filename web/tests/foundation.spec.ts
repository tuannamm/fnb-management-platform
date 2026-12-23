import { expect, test, type Page } from "@playwright/test";

const platform = "http://localhost:5173/";
const business = "http://localhost:5174/";

test.use({ timezoneId: "Asia/Ho_Chi_Minh", locale: "vi-VN" });

test.describe("TC-0.27 BR-462 connection is cut", () => {
  const at = (time: string) => new Date(`2026-12-23T${time}:00+07:00`);
  const bar = (page: Page) => page.getByRole("status").or(page.getByRole("alert")).filter({ hasText: "Mất kết nối" });
  const save = (page: Page) => page.getByRole("button", { name: "Lưu món" });

  /** Addresses of the API calls. Vite makes its own requests, which do not count. */
  function apiCalls(page: Page) {
    const calls: string[] = [];
    page.on("request", (r) => new URL(r.url()).pathname.startsWith("/api/") && calls.push(`${r.method()} ${r.url()}`));
    return calls;
  }

  async function openAt(page: Page, time: string) {
    await page.clock.setFixedTime(at(time));
    await page.goto(`${business}dev/sample`);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  }

  test("sending is blocked, the bar shows the last update and nothing is stored", async ({ page, context }) => {
    const calls = apiCalls(page);
    await openAt(page, "14:05");
    await page.getByLabel("Tên món").fill("Cà phê sữa 4821");
    await expect(bar(page)).toHaveCount(0);
    await expect(save(page)).toBeEnabled();

    await page.clock.setFixedTime(at("14:20"));
    await context.setOffline(true);

    // Soft checks show every missing part in one run.
    await expect.soft(bar(page), "bar about the lost connection").toBeVisible();
    await expect.soft(bar(page), "time of the last update, not the current time").toContainText("14:05");
    await expect.soft(save(page), "button that sends data").toBeDisabled();
    // The user may still press it, so force skips the wait for an enabled button.
    await save(page).click({ force: true });
    await save(page).press("Enter");
    await page.evaluate(() => new Promise((done) => requestAnimationFrame(() => requestAnimationFrame(done))));
    expect.soft(calls, "API calls while offline").toEqual([]);

    const stored = await page.evaluate(async () => ({
      local: Object.keys(localStorage),
      session: Object.keys(sessionStorage),
      databases: (await indexedDB.databases()).map((d) => d.name),
      caches: "caches" in window ? await caches.keys() : [],
    }));
    expect.soft(stored, "data stored on the device").toEqual({ local: [], session: [], databases: [], caches: [] });

    await context.setOffline(false);
    await expect(bar(page)).toHaveCount(0);
    await expect(save(page)).toBeEnabled();
    expect(calls, "nothing was kept for later sending").toEqual([]);
  });

  test("an answer of the API moves the time of the last update", async ({ page, context }) => {
    await page.route("**/api/v1/**", (route) => route.fulfill({ json: {} }));
    await openAt(page, "14:05");
    await page.clock.setFixedTime(at("14:10"));
    await save(page).press("Enter");
    await expect(page.getByText("Đã lưu", { exact: true })).toBeVisible();

    await page.clock.setFixedTime(at("14:20"));
    await context.setOffline(true);
    await expect(bar(page)).toContainText("14:10");
  });
});

for (const [name, address] of Object.entries({ platform, business })) {
  test(`TC-0.28 BR-793 empty ${name} application is usable without registering the device`, async ({ page }) => {
    const errors: string[] = [];
    page.on("console", (m) => m.type() === "error" && errors.push(m.text()));
    page.on("pageerror", (e) => errors.push(e.message));
    await page.goto(address);

    await expect(page.getByRole("banner")).toBeVisible();
    await expect(page.getByRole("banner")).toContainText("F&B PRO");
    await expect(page.getByRole("main").getByRole("heading", { level: 1 })).toBeInViewport({ ratio: 1 });
    const size = await page.evaluate(() => ({ content: document.documentElement.scrollWidth, screen: document.documentElement.clientWidth }));
    expect(size.content, "width of the content").toBeLessThanOrEqual(size.screen);

    expect(page.url(), "no redirect to another step").toBe(address);
    await expect(page.getByRole("dialog")).toHaveCount(0);
    await expect(page.getByText(/(đăng ký|kích hoạt|ghép nối) thiết bị/i)).toHaveCount(0);
    expect(errors).toEqual([]);
  });
}
