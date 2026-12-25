/*
 * A screenshot Operator took, in the article that shows it: marks are
 * drawn, moved with the keyboard and removed, the saved picture takes
 * the old one's place, and undo brings the old one back. A picture that
 * is no screenshot offers none of it.
 */
import { api } from "./support/customers";
import { keepScreenshot } from "./support/database";
import { createAccount, expect, inbox, test as it, signIn } from "./support/fixtures";

it("marks a screenshot and puts the new picture in the article", async ({ page, person, request }) => {
  await page.setViewportSize({ width: 1440, height: 900 });
  await createAccount(request, person, `Marks ${person.email.split("@")[0]?.split(".").at(-1) ?? ""}`);
  await signIn(page, person);
  await expect(page).toHaveURL(inbox);
  const centers = await api<{ id: string }[]>(page, "GET", "/help-centers");
  const article = await api<{ id: string }>(page, "POST", `/help-centers/${centers[0]?.id}/articles`, {
    title: "Find a conversation",
    body_markdown: "Open the inbox.",
  });
  await page.goto(`/d/help-center/${article.id}`);
  const body = page.getByRole("textbox", { name: "Article" });
  const image = body.locator("img");
  await expect(body).toBeVisible();
  const shot = await page.screenshot({ scale: "css" });

  const choosing = page.waitForEvent("filechooser");
  await body.getByText("Open the inbox.").click();
  await page.keyboard.press("End");
  await page.keyboard.press("Enter");
  await page.keyboard.type("/image");
  await page.getByRole("listbox", { name: "Blocks" }).getByRole("option", { name: /Image/ }).first().click();
  await (await choosing).setFiles({ name: "inbox.png", mimeType: "image/png", buffer: shot });
  await expect(image).toHaveAttribute("src", /^\/help-images\//);
  const before = (await image.getAttribute("src")) ?? "";
  await image.click();
  const bar = page.getByRole("toolbar", { name: "Image" });
  await expect(bar.getByRole("button", { name: "Remove image" })).toBeVisible();
  await expect(bar.getByRole("button", { name: "Mark" })).toHaveCount(0);

  await page.getByRole("button", { name: "Save draft" }).click();
  await expect(page.getByText("Draft saved")).toBeVisible();
  keepScreenshot(person.email, before, 1440, 900);
  await page.reload();
  await image.click();
  await expect(bar.getByRole("button", { name: "Retake" })).toHaveCount(0);
  await bar.getByRole("button", { name: "Mark" }).click();

  const editor = page.getByRole("dialog", { name: "Mark the screenshot" });
  const canvas = editor.getByRole("group", { name: "Screenshot" });
  await expect(canvas.getByRole("button", { name: "Frame" })).toBeVisible();
  const drag = async (from: [number, number], to: [number, number]) => {
    const box = await canvas.boundingBox();
    const at = ([x, y]: [number, number]) =>
      [(box?.x ?? 0) + ((box?.width ?? 0) * x) / 1440, (box?.y ?? 0) + ((box?.height ?? 0) * y) / 900] as const;
    await page.mouse.move(...at(from));
    await page.mouse.down();
    await page.mouse.move(...at(to), { steps: 4 });
    await page.mouse.up();
  };
  await editor.getByRole("button", { name: "Number", exact: true }).click();
  await drag([700, 300], [860, 340]);
  await drag([700, 400], [860, 440]);
  await expect(canvas.getByRole("button", { name: "Number 2" })).toBeVisible();
  await canvas.getByRole("button", { name: "Number 1" }).press("Delete");
  await expect(canvas.getByRole("button", { name: "Number 2" })).toHaveCount(0);
  await canvas.getByRole("button", { name: "Frame" }).press("Shift+ArrowRight");
  await expect(canvas.getByRole("button", { name: "Frame" })).toHaveAttribute("x", "310");
  await editor.getByRole("button", { name: "Blur" }).click();
  await drag([20, 20], [200, 60]);
  await editor.getByRole("button", { name: "Crop" }).click();
  await drag([10, 10], [1000, 700]);
  await expect(editor.getByRole("button", { name: "Show all of it" })).toBeVisible();
  if (process.env.SHOTS) {
    await page.screenshot({ path: `${process.env.SHOTS}/editor-${it.info().project.name}.png` });
  }
  await editor.getByRole("button", { name: "Save picture" }).click();
  await expect(editor).toBeHidden();
  await expect(image).not.toHaveAttribute("src", before);
  await expect
    .poll(() => image.evaluate((element) => (element as HTMLImageElement).naturalWidth))
    .toBeGreaterThanOrEqual(990);
  if (process.env.SHOTS) {
    await page.screenshot({ path: `${process.env.SHOTS}/saved-${it.info().project.name}.png` });
  }

  await body.press("ControlOrMeta+z");
  await expect(image).toHaveAttribute("src", before);
});
