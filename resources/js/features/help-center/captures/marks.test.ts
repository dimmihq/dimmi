import { describe, expect, it } from "vitest";

import { type CaptureMark, capturePath } from "@/lib/api/article-captures";

import {
  added,
  aimed,
  bounds,
  cropped,
  elementAt,
  inShape,
  markName,
  moved,
  pulled,
  settled,
  shaped,
  without,
} from "./marks";
import { placed, type Scene, stuck } from "./placing";
import { opened, stepped } from "./use-marking";

const size = { width: 1000, height: 600 };
const whole = { x: 0, y: 0, ...size };
const area = { x: 100, y: 100, width: 50, height: 20 };
const scene: Scene = { view: whole, elements: [area], look: { color: "blue", size: "medium" } };
const number: CaptureMark = { kind: "number", ...area, at: { x: 80, y: 110 } };

describe("marks on a screenshot", () => {
  it("moves a mark without letting it leave the picture", () => {
    expect(moved({ kind: "blur", ...area }, { x: -500, y: 5000 }, size)).toMatchObject({ x: 0, y: 580 });
    const arrow: CaptureMark = { kind: "arrow", ...area, from: { x: 200, y: 200 }, to: { x: 150, y: 120 } };
    expect(moved(arrow, { x: 10, y: 5 }, size)).toMatchObject({
      from: { x: 210, y: 205 },
      to: { x: 160, y: 125 },
      x: 160,
      y: 125,
      width: 50,
      height: 80,
    });
  });

  it("pulls a side no further than the other one", () => {
    expect(pulled(area, "e", { x: 5000, y: 0 }, size)).toEqual({ ...area, width: 900 });
    expect(pulled(area, "w", { x: 500, y: 0 }, size)).toEqual({ x: 130, y: 100, width: 20, height: 20 });
  });

  it("frames what was drawn around, with the room the saved picture leaves", () => {
    const frame = shaped({ kind: "box", ...area }, { x: 94, y: 94, width: 62, height: 32 });
    expect(frame).toMatchObject(area);
    expect(bounds(frame)).toEqual({ x: 94, y: 94, width: 62, height: 32 });
  });

  it("keeps an arrow straight with Shift", () => {
    const arrow: CaptureMark = { kind: "arrow", ...area, from: { x: 100, y: 100 }, to: { x: 150, y: 120 } };
    expect(aimed(arrow, "to", { x: 200, y: 104 }, true).to?.y).toBeCloseTo(100);
  });

  it("crops in a fixed shape, inside the picture", () => {
    const crop = cropped(whole, "se", { x: 800, y: 600 }, size, 1);
    expect(crop).toEqual({ x: 0, y: 0, width: 600, height: 600 });
    expect(inShape(whole, 1)).toEqual({ x: 200, y: 0, width: 600, height: 600 });
  });

  it("counts numbers in order, again after one is taken out", () => {
    const marks = added(added(added([], number), { kind: "arrow", ...area }), number);
    expect(marks.map(markName)).toEqual(["Number 1", "Arrow", "Number 2"]);
    expect(without(marks, 0).map(markName)).toEqual(["Arrow", "Number 1"]);
  });

  it("gives marks without a place one", () => {
    const [arrow, one] = settled([
      { kind: "arrow", ...area },
      { kind: "number", ...area },
    ]);
    expect(arrow?.from && arrow.to && one?.at).toBeTruthy();
  });

  it("knows a kept picture from any other", () => {
    expect(capturePath("https://help.acme.com/help-images/0a1b-2c.png#w=50")).toBe("/help-images/0a1b-2c.png");
    expect(capturePath("https://example.com/cat.png")).toBeNull();
  });
});

describe("placing a mark with one click", () => {
  it("takes the smallest thing under the pointer", () => {
    expect(elementAt([whole, area], { x: 110, y: 110 })).toEqual(area);
    expect(elementAt([area], { x: 10, y: 10 })).toBeNull();
  });

  it("takes the button when the pointer is on its words, and not the row around it", () => {
    const [words, button, row] = [
      { x: 1171, y: 95, width: 77, height: 19 },
      { x: 1142, y: 88, width: 114, height: 34 },
      { x: 300, y: 80, width: 980, height: 50 },
    ];
    expect(elementAt([row, words, button], { x: 1200, y: 105 })).toEqual(button);
  });

  it("frames it, numbers it and points at it from open space", () => {
    expect(placed("box", area, { x: 110, y: 110 }, scene)).toMatchObject({ ...area, color: "blue" });
    expect(placed("number", area, { x: 110, y: 110 }, scene).at).toEqual({ x: 80, y: 110 });
    const { from, to } = placed("arrow", area, { x: 110, y: 110 }, scene);
    expect(elementAt([area], to ?? { x: 110, y: 110 })).toBeNull();
    expect((from?.y ?? 0) > (to?.y ?? 0)).toBe(true);
  });

  it("holds a line on an edge close to it", () => {
    expect(stuck({ x: 96, y: 300 }, [area], 6, 5)).toEqual({ spot: { x: 94, y: 300 }, guides: [{ x: 94 }] });
  });
});

describe("going back", () => {
  it("makes one step of a drag, and forgets what was undone once something else changes", () => {
    const start = opened({ marks: [number], crop: null });
    const at = (x: number) => ({ marks: [{ ...number, x }], crop: null });
    let state = stepped(stepped(stepped(start, { do: "show", next: at(1) }), { do: "show", next: at(2) }), {
      do: "keep",
    });
    expect(state.past).toHaveLength(1);
    state = stepped(state, { do: "undo" });
    expect(state.now).toEqual(start.now);
    expect(stepped(state, { do: "redo" }).now).toEqual(at(2));
    state = stepped(stepped(state, { do: "show", next: at(3) }), { do: "keep" });
    expect(state.future).toEqual([]);
  });

  it("keeps no step when nothing changed", () => {
    const start = opened({ marks: [number], crop: null });
    expect(stepped(start, { do: "keep" }).past).toEqual([]);
  });
});
