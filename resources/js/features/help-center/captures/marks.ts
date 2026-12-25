/*
 * The marks on a screenshot while a teammate places them: drawing an
 * area, moving and resizing one inside the picture, and keeping numbers
 * in the order they were placed. All sizes are the picture's own.
 */
import type { Area, CaptureMark, MarkKind } from "@/lib/api/article-captures";

export type Point = { x: number; y: number };
export type Size = { width: number; height: number };

/* The smallest mark and crop, so a stray click never makes one nobody can see. */
export const smallestMark = 8;
export const smallestCrop = 80;
/* The most marks the server keeps on one picture. */
export const mostMarks = 20;

const between = (value: number, low: number, high: number) => Math.min(Math.max(value, low), Math.max(low, high));

/*
 * drawn is the area between two points, kept inside the picture.
 */
export function drawn(from: Point, to: Point, size: Size): Area {
  const left = between(Math.min(from.x, to.x), 0, size.width);
  const top = between(Math.min(from.y, to.y), 0, size.height);

  return {
    x: left,
    y: top,
    width: between(Math.max(from.x, to.x), 0, size.width) - left,
    height: between(Math.max(from.y, to.y), 0, size.height) - top,
  };
}

/*
 * moved shifts an area without letting it leave the picture.
 */
export function moved<T extends Area>(area: T, by: Point, size: Size): T {
  return {
    ...area,
    x: between(area.x + by.x, 0, size.width - area.width),
    y: between(area.y + by.y, 0, size.height - area.height),
  };
}

/*
 * resized pulls an area's bottom right corner.
 */
export function resized<T extends Area>(area: T, by: Point, size: Size, smallest = smallestMark): T {
  return {
    ...area,
    width: between(area.width + by.x, smallest, size.width - area.x),
    height: between(area.height + by.y, smallest, size.height - area.y),
  };
}

/*
 * numbered gives the numbers 1, 2, 3 in the order they stand.
 */
export function numbered(marks: CaptureMark[]): CaptureMark[] {
  let next = 0;

  return marks.map((mark) => {
    if (mark.kind !== "number") {
      return mark;
    }
    next += 1;
    return { ...mark, number: next };
  });
}

/*
 * added puts a new mark on the picture, or nothing when the area is too
 * small to have been meant or the picture is full.
 */
export function added(marks: CaptureMark[], kind: MarkKind, area: Area): CaptureMark[] {
  if (area.width < smallestMark || area.height < smallestMark || marks.length >= mostMarks) {
    return marks;
  }

  return numbered([...marks, { kind, ...area }]);
}

export function without(marks: CaptureMark[], index: number): CaptureMark[] {
  return numbered(marks.filter((_, i) => i !== index));
}

export const kindNames: Record<MarkKind, string> = { arrow: "Arrow", box: "Frame", number: "Number", blur: "Blur" };

export function markName(mark: CaptureMark): string {
  return mark.kind === "number" ? `Number ${mark.number}` : kindNames[mark.kind];
}

/*
 * fitted sizes the picture to the window without letting it leave empty
 * room beside itself, so a point on the screen is a point in the picture.
 */
export function fitted(size: Size) {
  const ratio = size.width / size.height;

  return { aspectRatio: ratio, width: `min(100%, ${(62 * ratio).toFixed(2)}vh)` };
}
