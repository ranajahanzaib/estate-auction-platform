import { chromium } from "@playwright/test";
import { mkdir } from "node:fs/promises";
import { resolve } from "node:path";

const base = process.env.PLAYWRIGHT_BASE_URL || "http://localhost:3000";
const password = process.env.DEMO_PASSWORD;
if (!password || process.env.SHOWCASE_ALLOW_MUTATION !== "1") {
  throw new Error(
    "Use a disposable demo instance and set DEMO_PASSWORD and SHOWCASE_ALLOW_MUTATION=1.",
  );
}
const output = resolve(process.env.SHOWCASE_OUTPUT || "../../docs/screenshots");
await mkdir(output, { recursive: true });
const browser = await chromium.launch();
const options = {
  baseURL: base,
  viewport: { width: 1440, height: 960 },
  deviceScaleFactor: 1,
};
const operator = await browser.newContext(options);
const bidder = await browser.newContext(options);
const publicContext = await browser.newContext(options);
const page = await operator.newPage();
const errors = [];
for (const context of [operator, bidder, publicContext]) {
  context.on("page", (p) => p.on("pageerror", (e) => errors.push(e.message)));
}
async function request(context, path, data) {
  const response =
    data === undefined
      ? await context.request.get("/api" + path)
      : await context.request.post("/api" + path, { data });
  if (!response.ok())
    throw new Error("Request failed: " + path + " (" + response.status() + ")");
  return response.json();
}
async function shot(p, name) {
  await p.screenshot({
    path: resolve(output, name + ".png"),
    animations: "disabled",
  });
}
let started = false;
let estate;
try {
  const estates = await request(operator, "/estates");
  estate = estates.find((e) => e.slug === "maplewood-estate");
  if (!estate?.demo || estate.state !== "Preview")
    throw new Error("A fresh Maplewood demo in Preview is required.");
  await page.goto("/");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await page
    .getByLabel("Email", { exact: true })
    .fill("operator@lotnight.local");
  await page.getByLabel("Password", { exact: true }).fill(password);
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Sign in" })
    .click();
  await page.getByRole("button", { name: "Account", exact: true }).waitFor();
  await request(operator, "/estates/" + estate.id + "/control", {
    Action: "open",
  });
  started = true;
  await request(bidder, "/auth/login", {
    Email: "bidder@lotnight.local",
    Password: password,
  });
  await request(bidder, "/estates/" + estate.id + "/register", {});
  const snapshot = await request(bidder, "/estates/" + estate.id);
  const lot = snapshot.lots.find((l) => ["OPEN", "EXTENDED"].includes(l.state));
  if (!lot) throw new Error("No open lot was found.");
  await request(bidder, "/lots/" + lot.id + "/bid", {
    Maximum: lot.opening + 2 * lot.increment,
    Key: crypto.randomUUID(),
  });
  await page.getByText("Live", { exact: true }).first().waitFor();
  await page.getByRole("heading", { name: "The Maplewood Estate" }).waitFor();
  await shot(page, "overview");

  await page.getByRole("button", { name: "Inventory", exact: true }).click();
  await page.getByRole("heading", { name: "Inventory explorer" }).waitFor();
  await page.getByPlaceholder("Search lots, rooms or categories").fill("sofa");
  await page.getByRole("heading", { name: "Walnut three-seat sofa" }).waitFor();
  await page.getByPlaceholder("Search lots, rooms or categories").fill("");
  await page.getByLabel("Filter by room").selectOption("Living Room");
  await page.getByRole("heading", { name: "Oak side table" }).waitFor();
  await page.getByRole("button", { name: "Table view" }).click();
  await page.getByRole("columnheader", { name: "Opening bid" }).waitFor();
  await shot(page, "inventory");

  await page.getByRole("button", { name: "Live auction", exact: true }).click();
  await page
    .getByRole("heading", { name: "Live auction", exact: true })
    .waitFor();
  await page.getByText("Recent bids", { exact: true }).waitFor();
  await page.waitForFunction(() =>
    document.body.textContent.includes("Connected to auction server"),
  );
  await page
    .locator(".timer")
    .filter({ hasText: /^\d+s$/ })
    .waitFor();
  await shot(page, "auction-console");

  const bidderPage = await bidder.newPage();
  await bidderPage.goto("/sale/" + estate.slug);
  await bidderPage.getByRole("button", { name: "Auction room" }).click();
  await bidderPage.getByText("Connected to auction server").waitFor();
  await bidderPage.getByText("You are leading").waitFor();
  await bidderPage
    .locator(".timer")
    .filter({ hasText: /^\d+s$/ })
    .waitFor();
  await shot(bidderPage, "live-bidding");

  const publicPage = await publicContext.newPage();
  await publicPage.goto("/sale/" + estate.slug);
  await publicPage.getByRole("heading", { name: "Estate catalog" }).waitFor();
  await shot(publicPage, "storefront");

  await request(operator, "/estates/" + estate.id + "/control", {
    Action: "end",
  });
  started = false;
  const riverside = estates.find((e) => e.slug === "riverside-collection");
  if (!riverside?.demo) throw new Error("Riverside demo not found.");
  await page.getByLabel("Select estate").selectOption(riverside.id);
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  await page.getByText("Hammer total", { exact: true }).waitFor();
  await page.getByRole("heading", { name: "Sales by room" }).waitFor();
  await shot(page, "settlement");
  await page.getByLabel("Select estate").selectOption(estate.id);
  await page.getByRole("heading", { name: "Sales by room" }).waitFor();
  await page.getByRole("rowheader", { name: "Garden", exact: true }).waitFor();
  await page
    .getByRole("heading", { name: "Sales by room" })
    .evaluate((el) => el.parentElement.scrollIntoView({ block: "start" }));
  await page.waitForTimeout(500);
  await shot(page, "room-sales");
  if (errors.length) throw new Error("Browser errors: " + errors.join("; "));
} finally {
  if (started && estate) {
    try {
      await request(operator, "/estates/" + estate.id + "/control", {
        Action: "end",
      });
    } catch {}
  }
  await browser.close();
}
