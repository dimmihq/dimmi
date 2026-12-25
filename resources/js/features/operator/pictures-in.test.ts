import { expect, it } from "vitest";

import { picturesIn } from "./pictures-in";

it("lists each kept picture once and leaves out other sites", () => {
  const text =
    "1. Open it.\n\n   ![The menu](/help-images/a1-b2.png#w=50)\n\n![](/help-images/c3.png)\n![x](https://evil.test/p.png)";
  expect(picturesIn([text, text])).toEqual([
    { src: "/help-images/a1-b2.png", alt: "The menu" },
    { src: "/help-images/c3.png", alt: "" },
  ]);
});
