import { api } from "./support/customers";
import { createAccount, expect, inbox, test as it, signIn } from "./support/fixtures";

it.describe("help center MCP", () => {
  it.beforeEach(async ({ page, person, request }) => {
    await createAccount(request, person, `Agents ${person.email.split("@")[0]?.split(".").at(-1) ?? ""}`);
    await signIn(page, person);
    await expect(page).toHaveURL(inbox);
  });

  it("copies the address that connects an AI app from an article's menu", async ({ page, guest }) => {
    const centers = await api<{ id: string; subdomain: string; url: string }[]>(page, "GET", "/help-centers");
    const center = centers[0] ?? { id: "", subdomain: "", url: "" };
    const article = await api<{ id: string }>(page, "POST", `/help-centers/${center.id}/articles`, {
      title: "Reset your password",
      body_markdown: "Open **Settings** and pick Password.",
    });
    await api(page, "POST", `/articles/${article.id}/publications`, {});

    await guest.context().grantPermissions(["clipboard-read", "clipboard-write"]);
    await guest.goto(`/hc/${center.subdomain}/articles/reset-your-password`);
    await guest.getByLabel("More ways to use this page").click();
    await guest.getByRole("button", { name: "Connect to Claude, ChatGPT, or Cursor" }).click();
    await expect(guest.getByRole("button", { name: "Copied" })).toBeVisible();
    expect(await guest.evaluate(() => navigator.clipboard.readText())).toBe(`${center.url}/mcp`);
  });
});
