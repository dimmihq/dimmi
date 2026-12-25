import { describe, expect, it } from "vitest";

import { capturePath } from "@/lib/api/article-captures";

import { added, drawn, markName, moved, resized, without } from "./marks";

const size = { width: 1000, height: 600 };
const area = { x: 100, y: 100, width: 50, height: 20 };

describe("marks on a screenshot", () => {
  it("draws from any corner and stays inside the picture", () => {
    expect(drawn({ x: 60, y: 40 }, { x: 10, y: 20 }, size)).toEqual({ x: 10, y: 20, width: 50, height: 20 });
    expect(drawn({ x: 990, y: 590 }, { x: 1200, y: 900 }, size)).toEqual({ x: 990, y: 590, width: 10, height: 10 });
  });

  it("moves and resizes without leaving the picture", () => {
    expect(moved(area, { x: -500, y: 5000 }, size)).toEqual({ ...area, x: 0, y: 580 });
    expect(resized(area, { x: 5000, y: -500 }, size)).toEqual({ ...area, width: 900, height: 8 });
  });

  it("ignores a stray click", () => {
    expect(added([], "arrow", { ...area, width: 2 })).toEqual([]);
  });

  it("counts numbers in order, again after one is taken out", () => {
    const marks = added(added(added([], "number", area), "arrow", area), "number", area);
    expect(marks.map(markName)).toEqual(["Number 1", "Arrow", "Number 2"]);
    expect(without(marks, 0).map(markName)).toEqual(["Arrow", "Number 1"]);
  });

  it("knows a kept picture from any other", () => {
    expect(capturePath("https://help.acme.com/help-images/0a1b-2c.png#w=50")).toBe("/help-images/0a1b-2c.png");
    expect(capturePath("https://example.com/cat.png")).toBeNull();
  });
});
