import { expect, test } from "@playwright/test";

test.describe("listing search", () => {
  test("Springfield ranking order with fixed as-of", async ({ page }) => {
    await page.goto("/");
    await page.getByLabel(/Target budget/i).fill("450000");
    await page.getByLabel(/^City$/i).fill("Springfield");
    await page.getByLabel(/Page size/i).fill("10");
    await page.getByRole("button", { name: "Search" }).click();

    await expect(page.getByRole("table")).toBeVisible();
    const rows = page.locator("tbody tr");
    await expect(rows).toHaveCount(4);

    // With --as-of 2026-09-05 and budget 450000, nearer/fresher Springfield rows lead.
    // A1 ($450k, 2026-08-29) should rank above B7 ($452k, older).
    await expect(rows.nth(0)).toContainText("123 Main St, Apt 4B");
    await expect(rows.nth(1)).toContainText("123 Main Street, Unit 4B");
    await expect(page.getByText(/Showing 1–4 of 4 listings/)).toBeVisible();
  });

  test("combined filters and pagination preserve applied city", async ({ page }) => {
    await page.goto("/");
    await page.getByLabel(/Target budget/i).fill("450000");
    await page.getByLabel(/^City$/i).fill("Springfield");
    await page.getByLabel(/Page size/i).fill("2");
    await page.getByRole("button", { name: "Search" }).click();
    await expect(page.locator("tbody tr")).toHaveCount(2);

    // Edit draft city without submitting — pagination must still use Springfield.
    await page.getByLabel(/^City$/i).fill("Fairfax");
    await page.getByRole("button", { name: "Next" }).click();
    await expect(page.getByText("Page 2 of 2", { exact: true })).toBeVisible();
    await expect(page.getByText(/filters edited/i)).toBeVisible();
    await expect(page.locator("tbody tr").first()).toContainText("Springfield");
  });

  test("unknown city shows empty-results message", async ({ page }) => {
    await page.goto("/");
    await page.getByLabel(/Target budget/i).fill("450000");
    await page.getByLabel(/^City$/i).fill("Atlantis");
    await page.getByRole("button", { name: "Search" }).click();
    await expect(page.getByText(/No listings matched/i)).toBeVisible();
    await expect(page.getByRole("table")).toHaveCount(0);
  });

  test("reset clears draft city without searching", async ({ page }) => {
    await page.goto("/");
    await page.getByLabel(/^City$/i).fill("Reston");
    await page.getByRole("button", { name: "Reset" }).click();
    await expect(page.getByLabel(/^City$/i)).toHaveValue("");
    await expect(page.getByLabel(/Target budget/i)).toHaveValue("450000");
  });

  test("aborted search request shows alert and Retry", async ({ page }) => {
    await page.route("**/api/listings/search**", (route) => route.abort());
    await page.goto("/");
    await page.getByRole("button", { name: "Search" }).click();
    await expect(page.getByRole("alert")).toBeVisible();
    await expect(page.getByRole("button", { name: "Retry" })).toBeVisible();
  });
});
