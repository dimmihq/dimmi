/*
 * The screenshots settings against the real server: the empty page says
 * what they are for, the form checks each field, a product is kept with
 * its password out of sight, changes in the test account start off and
 * can be allowed, moving the product asks for the password again, and
 * removing it asks first.
 */
import { createAccount, expect, inbox, test as it, signIn } from "./support/fixtures";

it("connects a product, allows changes in its test account and removes it", async ({ page, person, request }) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await createAccount(request, person, `Shots ${person.email.split("@")[0]?.split(".").at(-1) ?? ""}`);
  await signIn(page, person);
  await expect(page).toHaveURL(inbox);
  await page.goto("/d/settings/screenshots");
  await expect(page.getByRole("heading", { name: "Put real screenshots in your articles" })).toBeVisible();

  await page.getByRole("button", { name: "Connect your product" }).click();
  const form = page.getByRole("dialog", { name: "Connect your product" });
  await form.getByRole("textbox", { name: "Email or username" }).fill("maya");
  await form.getByRole("button", { name: "Connect product" }).click();
  await expect(form.getByText("Give the product a name.")).toBeVisible();
  await expect(form.getByText("Enter the full address, starting with https://.")).toBeVisible();
  await expect(form.getByText("Enter the test account's password.")).toBeVisible();

  await form.getByRole("textbox", { name: "Name", exact: true }).fill("Orbit");
  await form.getByRole("textbox", { name: "Address", exact: true }).fill("https://app.example.com");
  await form.getByLabel("Password").fill("orbit-lantern");
  await expect(form.getByRole("switch", { name: "Allow changes in this account" })).not.toBeChecked();
  await form.getByRole("button", { name: "Connect product" }).click();
  await expect(form).toBeHidden();

  const card = page.getByRole("region", { name: "Orbit" });
  await expect(card).toContainText("app.example.com · maya · Only looks");

  await card.getByRole("button", { name: "Orbit options" }).click();
  await page.getByRole("button", { name: "Change details" }).click();
  const change = page.getByRole("dialog", { name: "Change Orbit" });
  await expect(change.getByLabel("Password")).toHaveValue("");
  await change.getByRole("switch", { name: "Allow changes in this account" }).press("Space");
  await change.getByRole("textbox", { name: "Address", exact: true }).fill("https://other.example.com");
  await change.getByRole("button", { name: "Save" }).click();
  await expect(change.getByText("Enter the password again when you change where the product is.")).toBeVisible();
  await change.getByRole("textbox", { name: "Address", exact: true }).fill("https://app.example.com");
  await change.getByRole("button", { name: "Save" }).click();
  await expect(change).toBeHidden();
  await expect(card).toContainText("May make changes");

  await card.getByRole("button", { name: "Orbit options" }).click();
  await page.getByRole("button", { name: "Remove", exact: true }).click();
  await page.getByRole("alertdialog").getByRole("button", { name: "Remove" }).click();
  await expect(page.getByRole("heading", { name: "Put real screenshots in your articles" })).toBeVisible();
});
