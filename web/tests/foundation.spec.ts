import { expect, test, type Page } from "@playwright/test";

const platform = "http://localhost:5173/";
const business = "http://localhost:5174/";

test.use({ timezoneId: "Asia/Ho_Chi_Minh", locale: "vi-VN" });

test.describe("TC-0.27 BR-462 connection is cut", () => {
  const at = (time: string) => new Date(`2026-12-23T${time}:00+07:00`);
  const bar = (page: Page) => page.getByRole("status").or(page.getByRole("alert")).filter({ hasText: "Mất kết nối" });
  const save = (page: Page) => page.getByRole("button", { name: "Lưu món" });

  /** Addresses of the API calls. The requests of Vite and the check whether the server answers do not count. */
  function apiCalls(page: Page) {
    const calls: string[] = [];
    page.on("request", (r) => /^\/api\/(?!v1\/health$)/.test(new URL(r.url()).pathname) && calls.push(`${r.method()} ${r.url()}`));
    return calls;
  }

  async function openAt(page: Page, time: string) {
    await page.clock.setFixedTime(at(time));
    await page.goto(`${business}dev/sample`);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
  }

  test("sending is blocked, the bar shows the last update and nothing is stored", async ({ page, context }) => {
    const calls = apiCalls(page);
    // The answer of the server to the connection check, so that no real server is needed.
    let connected = true;
    await page.route("**/api/v1/health", (route) => (connected ? route.fulfill({ json: { status: "ok" } }) : route.abort()));
    await openAt(page, "14:05");
    await page.getByLabel("Tên món").fill("Cà phê sữa 4821");
    await expect(bar(page)).toHaveCount(0);
    await expect(save(page)).toBeEnabled();

    await page.clock.setFixedTime(at("14:20"));
    connected = false;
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

    connected = true;
    await context.setOffline(false);
    await expect(bar(page)).toHaveCount(0);
    await expect(save(page)).toBeEnabled();
    expect(calls, "nothing was kept for later sending").toEqual([]);
  });

  test("an answer of the API moves the time of the last update", async ({ page, context }) => {
    let connected = true;
    await page.route("**/api/v1/**", (route) => (connected ? route.fulfill({ json: {} }) : route.abort()));
    await openAt(page, "14:05");
    await page.clock.setFixedTime(at("14:10"));
    await save(page).press("Enter");
    await expect(page.getByText("Đã lưu", { exact: true })).toBeVisible();

    await page.clock.setFixedTime(at("14:20"));
    connected = false;
    await context.setOffline(true);
    await expect(bar(page)).toContainText("14:10");
  });

  test("a server that does not answer blocks saving until it answers again", async ({ page }) => {
    const calls = apiCalls(page);
    const uncaught: string[] = [];
    page.on("pageerror", (e) => uncaught.push(e.message));
    let up = false;
    await page.route("**/api/v1/**", (route) => (up ? route.fulfill({ json: { status: "ok" } }) : route.abort()));
    await page.clock.install({ time: at("14:05") });
    await page.goto(`${business}dev/sample`);
    await save(page).press("Enter");

    await expect.soft(page.getByText("Chưa lưu được", { exact: true }), "result of saving").toBeVisible({ timeout: 2000 });
    await expect.soft(bar(page), "bar although the device is online").toBeVisible({ timeout: 2000 });
    await expect.soft(save(page), "button that sends data").toBeDisabled({ timeout: 2000 });
    expect.soft(uncaught, "uncaught errors").toEqual([]);

    await page.clock.runFor(6_000);
    await expect.soft(bar(page), "bar while the server is still away").toBeVisible({ timeout: 2000 });

    up = true;
    await page.clock.runFor(6_000);
    await expect(bar(page)).toHaveCount(0);
    await expect(save(page)).toBeEnabled();
    expect(calls, "only the first attempt was sent").toEqual([`POST ${business}api/v1/sample`]);
  });

  test("a check that never gets an answer does not block saving for good", async ({ page }) => {
    let checks = 0;
    await page.route("**/api/v1/**", (route) => {
      if (route.request().method() === "POST") return route.abort();
      // The first check hangs, as on weak Wi-Fi. The later ones are answered.
      return ++checks === 1 ? undefined : route.fulfill({ json: { status: "ok" } });
    });
    await page.clock.install({ time: at("14:05") });
    await page.goto(`${business}dev/sample`);
    await save(page).press("Enter");
    await expect(bar(page)).toBeVisible();

    await page.clock.runFor(6_000);
    await expect.poll(() => checks).toBe(1);
    await expect(async () => {
      await page.clock.runFor(6_000);
      await expect(bar(page)).toHaveCount(0, { timeout: 200 });
    }).toPass({ timeout: 3000 });
    await expect(save(page)).toBeEnabled();
  });

  test("the bar stays in view on a long page", async ({ page, context }) => {
    await page.route("**/api/v1/**", (route) => route.abort());
    await openAt(page, "14:05");
    await page.getByRole("main").evaluate((main) => (main.style.minHeight = "4000px"));
    await context.setOffline(true);
    await expect(bar(page)).toBeInViewport({ ratio: 1 });
    await page.evaluate(() => window.scrollTo(0, document.documentElement.scrollHeight));
    await expect.poll(() => page.evaluate(() => window.scrollY)).toBeGreaterThan(2000);
    await expect(bar(page)).toBeInViewport({ ratio: 1, timeout: 2000 });
  });

  for (const [name, address] of Object.entries({ platform, business })) {
    test(`a change started offline in the ${name} application is not kept and sent later`, async ({ page, context }) => {
      const arrived: string[] = [];
      await page.route("**/api/v1/**", (route) => {
        if (route.request().method() === "POST") arrived.push(route.request().url());
        return route.fulfill({ json: {} });
      });
      await page.goto(address);
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
      await context.setOffline(true);

      // The change goes through the client of the application itself, with nothing but its default settings.
      const found = await page.evaluate(async (path) => {
        const { queryClient } = await import(path).catch(() => ({ queryClient: undefined }));
        if (!queryClient) return false;
        const mutationFn = async () => {
          if (!navigator.onLine) throw new Error("offline");
          await fetch("/api/v1/sample", { method: "POST" });
        };
        const change = queryClient.getMutationCache().build(queryClient, { mutationFn });
        change.execute(undefined).catch(() => {});
        Object.assign(window, { change, queryClient });
        return true;
      }, "/src/query.ts");
      expect(found, "the application exports queryClient from /src/query.ts").toBe(true);

      type Shared = { change: { state: { status: string; isPaused: boolean } }; queryClient: { resumePausedMutations(): Promise<unknown> } };
      const state = () => page.evaluate(() => { const { status, isPaused } = (window as unknown as Shared).change.state; return { status, isPaused }; });
      await expect.poll(state, { message: "the change fails at once instead of waiting", timeout: 2000 }).toEqual({ status: "error", isPaused: false });

      await context.setOffline(false);
      await page.evaluate(() => (window as unknown as Shared).queryClient.resumePausedMutations());
      expect(arrived, "changes sent after the connection is back").toEqual([]);
    });
  }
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
