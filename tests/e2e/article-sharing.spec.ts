import { api } from "./support/customers";
import { createAccount, expect, inbox, test as it, signIn } from "./support/fixtures";

it.describe("article search and sharing", () => {
  it.beforeEach(async ({ page, person, request }) => {
    await page.setViewportSize({ width: 1440, height: 1000 });
    await createAccount(request, person, `Docs ${person.email.split("@")[0]?.split(".").at(-1) ?? ""}`);
    await signIn(page, person);
    await expect(page).toHaveURL(inbox);
  });

  it("publishes a search title, a picture and hiding from search engines", async ({ page }) => {
    await page.goto("/d/help-center");
    const centers = await api<{ id: string; subdomain: string }[]>(page, "GET", "/help-centers");
    const center = centers[0] ?? { id: "", subdomain: "" };
    const article = await api<{ id: string }>(page, "POST", `/help-centers/${center.id}/articles`, {
      title: "Exports",
      body_markdown: "Open **Orders** and click **Export**.",
    });
    await api(page, "POST", `/articles/${article.id}/publications`, {});
    const reader = `/hc/${center.subdomain}/articles/exports`;
    const drawn = await page.request.get(`${reader}/social.png`);
    expect(drawn.headers()["content-type"]).toBe("image/png");

    await page.goto(`/d/help-center/${article.id}`);
    await page.getByRole("button", { name: "Settings" }).click();
    const settings = page.getByRole("dialog", { name: "Article settings" });
    const sharing = settings.getByRole("region", { name: "Search and sharing" });
    await sharing.getByLabel("Search title").fill("Export your orders to CSV");
    await sharing.locator("label", { has: page.getByRole("switch", { name: "Hide from search engines" }) }).click();
    await expect(sharing.getByRole("switch", { name: "Hide from search engines" })).toBeChecked();
    await sharing
      .locator("input[type=file]")
      .setInputFiles({ name: "card.png", mimeType: "image/png", buffer: await drawn.body() });
    await expect(sharing.getByRole("img", { name: "Social preview" })).toHaveJSProperty("naturalWidth", 1200);
    await settings.getByRole("button", { name: "Done" }).click();

    await page.getByRole("button", { name: "Publish", exact: true }).click();
    await page.getByRole("alertdialog").getByRole("button", { name: "Publish" }).click();
    await expect.poll(async () => (await page.request.get(reader)).headers()["x-robots-tag"]).toBe("noindex");
    await page.goto(reader);
    await expect(page).toHaveTitle("Export your orders to CSV");
    await expect(page.getByRole("heading", { level: 1, name: "Exports" })).toBeVisible();
    await expect(page.locator('meta[property="og:image"]')).toHaveAttribute(
      "content",
      /\/help-images\/[0-9a-f-]+\.png$/,
    );
  });
});
