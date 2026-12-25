/*
 * A screenshot Operator took, in the article that shows it: marks are
 * placed with a click, drawn, written and removed, the saved picture takes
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
  const bars = {
    tools: editor.getByRole("toolbar", { name: "Tools" }),
    crop: editor.getByRole("toolbar", { name: "Crop" }),
  };
  const selected = editor.getByRole("toolbar", { name: "Selected mark" });
  const mark = (name: string) => canvas.getByRole("button", { name, exact: true });
  const tool = (name: string) => bars.tools.getByRole("button", { name }).click();
  await expect(mark("Frame")).toBeVisible();
  /* A point of the picture on the screen, wherever the picture lies just now. */
  const at = (x: number, y: number) =>
    canvas.evaluate(
      (svg, point) => {
        const spot = new DOMPoint(point.x, point.y).matrixTransform((svg as SVGSVGElement).getScreenCTM() ?? undefined);
        return [spot.x, spot.y] as const;
      },
      { x, y },
    );
  const click = async (x: number, y: number) => page.mouse.click(...(await at(x, y)));
  const drag = async (from: [number, number], to: [number, number]) => {
    const [start, end] = [await at(...from), await at(...to)];
    await page.mouse.move(...start);
    await page.mouse.down();
    await page.mouse.move(...end, { steps: 4 });
    await page.mouse.up();
  };

  /* One click on something in the picture gives the frame its shape. */
  await tool("Frame");
  await page.mouse.move(...(await at(760, 320)));
  await expect(canvas.getByTestId("hovered")).toBeVisible();
  await click(760, 320);
  await expect(mark("Frame")).toHaveCount(2);
  await selected.getByRole("button", { name: "Blue" }).click();
  await selected.getByRole("button", { name: "Large" }).click();
  await selected.getByRole("button", { name: "Duplicate" }).click();
  await expect(mark("Frame")).toHaveCount(3);
  await page.keyboard.press("ControlOrMeta+z");
  await expect(mark("Frame")).toHaveCount(2);
  await page.keyboard.press("ControlOrMeta+Shift+z");
  await expect(mark("Frame")).toHaveCount(3);
  await page.keyboard.press("ControlOrMeta+z");

  await page.keyboard.press("n");
  await click(760, 320);
  await click(500, 500);
  await expect(mark("Number 2")).toBeVisible();
  await mark("Number 1").press("Delete");
  await expect(mark("Number 2")).toHaveCount(0);

  await page.keyboard.press("t");
  await click(300, 600);
  await page.keyboard.type("Start here");
  await page.keyboard.press("Enter");
  await expect(mark("Text: Start here")).toBeVisible();
  await page.keyboard.press("a");
  await drag([900, 600], [780, 400]);
  await expect(mark("Arrow")).toBeVisible();
  await tool("Blur");
  await drag([20, 20], [200, 60]);
  await expect(mark("Blur")).toBeVisible();

  await tool("Crop");
  await expect(bars.crop.getByRole("button", { name: "Free" })).toBeVisible();
  await expect.poll(async () => (await at(1440, 900))[0] - (await at(0, 0))[0]).toBeGreaterThan(400);
  await drag([1440, 900], [1000, 700]);
  await bars.crop.getByRole("button", { name: "Apply" }).click();
  await expect(editor.getByText("1000 × 700")).toBeVisible();
  if (process.env.SHOTS) {
    await page.screenshot({ path: `${process.env.SHOTS}/editor-${it.info().project.name}.png` });
  }

  /* Closing asks before anything is thrown away. */
  await editor.getByRole("button", { name: "Close" }).click();
  await page.getByRole("button", { name: "Keep editing" }).click();
  await editor.getByRole("button", { name: "Done" }).click();
  await expect(editor).toBeHidden();
  await expect(image).not.toHaveAttribute("src", before);
  await expect.poll(() => image.evaluate((element) => (element as HTMLImageElement).naturalWidth)).toBe(1000);
  if (process.env.SHOTS) {
    await page.screenshot({ path: `${process.env.SHOTS}/saved-${it.info().project.name}.png` });
  }

  await body.press("ControlOrMeta+z");
  await expect(image).toHaveAttribute("src", before);
});
