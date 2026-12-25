/*
 * A fix Operator suggests after checking an article's facts: the line
 * that proves it stands above the article, and once the fix is accepted
 * the article says when its facts were last checked.
 */
import { api } from "./support/customers";
import { factCheck } from "./support/database";
import { createAccount, expect, inbox, test as it, signIn } from "./support/fixtures";

it("shows the proof of a fix, and when the article was last checked", async ({ page, person, request }) => {
  await createAccount(request, person, `Facts ${person.email.split("@")[0]?.split(".").at(-1) ?? ""}`);
  await signIn(page, person);
  await expect(page).toHaveURL(inbox);
  const centers = await api<{ id: string }[]>(page, "GET", "/help-centers");
  const article = await api<{ id: string }>(page, "POST", `/help-centers/${centers[0]?.id}/articles`, {
    title: "Export your contacts",
    body_markdown:
      "Open **Contacts** and click **Export**.\n\nThe file is ready within a minute. Exports expire after 14 days.",
  });
  factCheck(person.email, "Export your contacts", {
    find: "14 days",
    replace: "7 days",
    quote: "const exportExpiryDays = 7;",
  });

  await page.goto(`/d/help-center/${article.id}`);
  const proof = page.getByRole("list", { name: "Proof" });
  await expect(proof).toContainText("Shown in src/export.ts in acme/app");
  await expect(proof).toContainText("const exportExpiryDays = 7;");
  await expect(page.getByText(/^Last fact check/)).toHaveCount(0);
  if (process.env.SHOTS) {
    await page.waitForTimeout(600);
    await page.screenshot({ path: `${process.env.SHOTS}/facts-fix-${it.info().project.name}.png` });
  }

  await page.getByRole("button", { name: "Accept changes" }).click();
  await expect(proof).toHaveCount(0);
  await expect(page.getByText(/^Last fact check/)).toBeVisible();
  await expect(page.getByText("The text changed since, so it is checked again soon.")).toBeVisible();
  if (process.env.SHOTS) {
    await page.waitForTimeout(600);
    await page.screenshot({ path: `${process.env.SHOTS}/facts-after-${it.info().project.name}.png` });
  }
});
