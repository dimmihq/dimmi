import { describe, expect, it } from "vitest";

import { blocksOf, inlinesOf } from "./markdown";

describe("inlinesOf", () => {
  it("reads emphasis, code and links", () => {
    expect(inlinesOf("a **b** `c` [d](https://e.co)")).toEqual([
      { text: "a " },
      { text: "b", bold: true },
      { text: " " },
      { text: "c", code: true },
      { text: " " },
      { text: "d", href: "https://e.co" },
    ]);
  });

  it("leaves a full stop out of a bare link", () => {
    expect(inlinesOf("See https://e.co/x.")).toEqual([
      { text: "See " },
      { text: "https://e.co/x", href: "https://e.co/x" },
      { text: "." },
    ]);
  });

  it("never links to anything that runs", () => {
    expect(inlinesOf("[x](javascript:alert)").every((part) => !part.href)).toBe(true);
  });

  it("keeps snake_case words whole", () => {
    expect(inlinesOf("a snake_case_word")).toEqual([{ text: "a snake_case_word" }]);
  });
});

describe("blocksOf", () => {
  it("splits paragraphs, lists and code", () => {
    const kinds = blocksOf("Hi\n\n1. one\n2. two\n\n```\nx = 1\n```\n\n> said").map((block) => block.kind);

    expect(kinds).toEqual(["paragraph", "item", "item", "code", "quote"]);
  });
});

it("joins lines that follow each other and keeps an unclosed code block", () => {
  expect(blocksOf("a\nb\n> c\n> d\n# e\n```\nf")).toEqual([
    { kind: "paragraph", inlines: [{ text: "a\nb" }] },
    { kind: "quote", inlines: [{ text: "c\nd" }] },
    { kind: "heading", inlines: [{ text: "e" }] },
    { kind: "code", text: "f" },
  ]);
});
