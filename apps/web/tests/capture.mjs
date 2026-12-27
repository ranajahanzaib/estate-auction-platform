import { chromium } from "playwright";
const browser = await chromium.launch();
const page = await browser.newPage({
  viewport: { width: 1440, height: 1000 },
  deviceScaleFactor: 1,
});
await page.goto(process.env.PLAYWRIGHT_BASE_URL || "http://localhost:3000");
await page.getByRole("heading", { name: "The Maplewood Estate" }).waitFor();
await page.screenshot({
  path: "../../docs/images/estate-overview.png",
  fullPage: true,
});
await browser.close();
