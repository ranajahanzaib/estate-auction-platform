import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";
test("estate overview and catalog are backed by the demo API", async ({
  page,
}) => {
  await page.goto("/");
  await expect(
    page.getByRole("heading", { name: "The Maplewood Estate" }),
  ).toBeVisible();
  await expect(page.getByText("100", { exact: true })).toBeVisible();
  await page.getByRole("button", { name: "Explore inventory" }).click();
  await page
    .getByPlaceholder("Search lots, rooms or categories")
    .fill("Walnut three-seat sofa");
  await expect(
    page.getByRole("heading", { name: "Walnut three-seat sofa" }),
  ).toBeVisible();
});
test("public storefront and accessible navigation", async ({ page }) => {
  await page.goto("/sale/maplewood-estate");
  await expect(
    page.getByRole("heading", { name: "The Maplewood Estate" }),
  ).toBeVisible();
  const results = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa"])
    .analyze();
  expect(results.violations).toEqual([]);
});
test("operator creates an estate and a bidder competes over the live socket", async ({
  page,
  browser,
}) => {
  page.on("dialog", (dialog) => dialog.accept());
  await page.goto("/");
  await page.getByRole("button", { name: "Sign in" }).click();
  await page
    .getByLabel("Email", { exact: true })
    .fill("operator@lotnight.local");
  await page
    .getByLabel("Password", { exact: true })
    .fill(process.env.DEMO_PASSWORD || "");
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Sign in" })
    .click();
  await expect(
    page.getByRole("button", { name: "Account", exact: true }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  await expect(
    page.getByRole("heading", { name: "Sales by room" }),
  ).toBeVisible();
  await expect(
    page.getByRole("table", { name: "Room sales data" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Overview", exact: true }).click();
  await page.getByRole("button", { name: "New estate" }).click();
  await page
    .getByLabel("Title", { exact: true })
    .fill("Playwright Estate " + Date.now());
  await page
    .getByLabel("Description", { exact: true })
    .fill("Browser verification");
  await page.getByRole("button", { name: "Continue" }).click();
  await page.getByLabel("City", { exact: true }).fill("Hudson");
  await page
    .getByLabel("Address", { exact: true })
    .fill("Private test address");
  await page.getByRole("button", { name: "Create estate" }).click();
  await page.getByRole("button", { name: "Close", exact: true }).click();
  await page.getByRole("button", { name: "Inventory", exact: true }).click();
  await page.getByRole("button", { name: "Add lot" }).click();
  for (const [name, value] of Object.entries({
    title: "Test chair",
    description: "Used chair",
    room: "Study",
    category: "Furniture",
    condition: "Surface wear",
    opening: "25",
    increment: "5",
  })) {
    await page
      .getByRole("dialog")
      .getByLabel(name, { exact: true })
      .fill(value);
  }
  await page.getByRole("button", { name: "Save lot" }).click();
  await expect(page.getByRole("heading", { name: "Test chair" })).toBeVisible();
  await page.getByRole("button", { name: "Live auction", exact: true }).click();
  await page.getByRole("button", { name: "Control room" }).click();
  await page.getByRole("button", { name: "Publish catalog" }).click();
  await page.getByRole("button", { name: "Control room" }).click();
  await page.getByRole("button", { name: "Start auction" }).click();
  await expect(page.getByText("Connected to auction server")).toBeVisible({
    timeout: 15000,
  });
  const estate = await page.getByLabel("Select estate").inputValue();
  const bidder = await browser.newContext({
    baseURL: process.env.PLAYWRIGHT_BASE_URL || "http://localhost:3000",
  });
  const login = await bidder.request.post("/api/auth/login", {
    data: {
      Email: "bidder@lotnight.local",
      Password: process.env.DEMO_PASSWORD || "",
    },
  });
  expect(login.ok()).toBeTruthy();
  expect(
    (
      await bidder.request.post("/api/estates/" + estate + "/register", {
        data: {},
      })
    ).ok(),
  ).toBeTruthy();
  const snapshot = await (
    await bidder.request.get("/api/estates/" + estate)
  ).json();
  const lot = snapshot.lots[0].id;
  expect(
    (
      await bidder.request.post("/api/lots/" + lot + "/bid", {
        data: { Maximum: 5000, Key: crypto.randomUUID() },
      })
    ).ok(),
  ).toBeTruthy();
  await expect(page.getByText("Recent bids")).toBeVisible();
  await expect(page.getByText("$25", { exact: true }).last()).toBeVisible();
  await bidder.close();
});
test("public bidder room synchronizes before enabling bidding", async ({
  page,
}) => {
  await page.goto("/sale/maplewood-estate");
  await page.getByRole("button", { name: "Auction room" }).click();
  await expect(
    page.getByRole("heading", { name: "The Maplewood Estate" }),
  ).toBeVisible();
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await page.getByLabel("Email", { exact: true }).fill("bidder@lotnight.local");
  await page
    .getByLabel("Password", { exact: true })
    .fill(process.env.DEMO_PASSWORD || "");
  await page
    .getByRole("button", { name: "Sign in", exact: true })
    .last()
    .click();
  await expect(
    page.getByRole("button", { name: /^(Registered|Register for sale)$/ }),
  ).toBeVisible();
  if (
    await page
      .getByRole("button", { name: "Register for sale", exact: true })
      .isVisible()
  ) {
    await page
      .getByRole("button", { name: "Register for sale", exact: true })
      .click();
    await page.getByRole("button", { name: "Register", exact: true }).click();
  }
  await expect(page.getByText("Connected to auction server")).toBeVisible();
  await expect(
    page.getByRole("button", { name: "Place maximum bid" }),
  ).toBeVisible();
});

test("settlement reports preserve fractional currency amounts", async ({
  page,
}) => {
  await page.goto("/");
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await page
    .getByLabel("Email", { exact: true })
    .fill("operator@lotnight.local");
  await page
    .getByLabel("Password", { exact: true })
    .fill(process.env.DEMO_PASSWORD || "");
  await page
    .getByRole("dialog")
    .getByRole("button", { name: "Sign in" })
    .click();
  await page
    .getByLabel("Select estate")
    .selectOption({ label: "Riverside Collection" });
  await page.getByRole("button", { name: "Reports", exact: true }).click();
  await expect(page.getByText("$86.25", { exact: true })).toBeVisible();
});
