import { api } from "./support/customers";
import { createAccount, expect, inbox, test as it, signIn } from "./support/fixtures";

it.describe("operator", () => {
  it.beforeEach(async ({ page, person, request }) => {
    await page.setViewportSize({ width: 1440, height: 900 });
    await createAccount(request, person, `Operator ${person.email.split("@")[0]?.split(".").at(-1) ?? ""}`);
    await signIn(page, person);
    await expect(page).toHaveURL(inbox);
  });

  it("keeps spending features off until an admin turns them on, and sets what Operator may change", async ({
    page,
  }) => {
    await page.goto("/d/settings/operator");
    await expect(page.getByRole("switch", { name: "Operator", exact: true })).toBeChecked();
    await expect(page.getByRole("switch", { name: "Brief conversations as they open" })).not.toBeChecked();
    await expect(page.getByRole("switch", { name: "Triage new conversations" })).not.toBeChecked();

    const conversations = page.getByRole("radiogroup", { name: "Conversations changes" });
    await conversations.getByRole("radio", { name: "On its own" }).click();
    await expect(conversations.getByRole("radio", { name: "On its own" })).toBeChecked();
    await expect(
      page.getByRole("radiogroup", { name: "Help articles changes" }).getByRole("radio", { name: "On its own" }),
    ).toHaveCount(0);
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByRole("button", { name: "Save", exact: true })).toHaveCount(0);

    await page.reload();
    await expect(
      page.getByRole("radiogroup", { name: "Conversations changes" }).getByRole("radio", { name: "On its own" }),
    ).toBeChecked();
  });

  it("shows Operator's usage on its own page, and its chats beside a conversation", async ({ page }) => {
    await page.goto("/d/operator");
    await expect(page).toHaveURL(/\/d\/[^/]+\/operator$/);
    await expect(page.getByRole("heading", { level: 1, name: "Operator" })).toBeVisible();
    await expect(page.getByRole("tab", { name: "Overview", selected: true })).toBeVisible();
    await expect(page.getByRole("region", { name: "Operator this month" })).toBeVisible();
    await page.getByRole("tab", { name: "Routines" }).click();
    await expect(page).toHaveURL(/\/d\/[^/]+\/operator\/routines$/);
    await expect(page.getByText("Start from a template")).toBeVisible();

    const inboxes = await api<{ id: string }[]>(page, "GET", "/inboxes");
    const created = await api<{ id: string }>(page, "POST", "/conversations", {
      inbox_id: inboxes[0]?.id,
      author: "contact",
      subject: "Charged twice",
      body: "I was charged twice in March.",
      contact: { email: "ana.lima@example.com", name: "Ana Lima" },
    });
    await page.goto(`/d/inbox/all/${created.id}`);
    const pane = page.getByRole("region", { name: "Operator" });
    await expect(pane.getByRole("button", { name: "Past chats" })).toBeDisabled();
    await pane.getByRole("button", { name: "Brief me" }).click();
    // The "Thinking" line can still be on screen when the answer lands, so the
    // answer is found by its own words, not by being the only line.
    await expect(
      pane
        .getByRole("list", { name: "Operator chat" })
        .getByRole("listitem")
        .filter({ hasText: "Something went wrong" }),
    ).toHaveText("Something went wrong while I was working on this. Try again in a moment.");
  });

  it("keeps the run beside the routine, and unsaved edits, when a run ends", async ({ page }) => {
    const routine = await api<{ id: string }>(page, "POST", "/operator/routines", {
      template_key: "tpl_knowledge_gap_finder",
      timezone: "Europe/Berlin",
    });
    await page.goto(`/d/routines/${routine.id}`);
    const name = page.getByRole("textbox", { name: "Name", exact: true });
    await name.fill("Gaps, every week");
    await page.getByRole("button", { name: "Run now" }).click();
    const panel = page.getByRole("region", { name: "Operator" });
    await expect(panel).toBeVisible();
    await expect(page.getByRole("button", { name: /Run now · .* took / })).toBeVisible({ timeout: 30_000 });
    await expect(panel).toBeVisible();
    await page.getByRole("tab", { name: "Build" }).click();
    await expect(name).toHaveValue("Gaps, every week");
  });
});
