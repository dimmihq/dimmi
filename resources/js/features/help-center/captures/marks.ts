/*
 * The marks on a screenshot while a teammate places them. Everything here
 * is measured in the picture's own size and knows nothing of the screen.
 * A mark moved by hand is from then on about the place it was put at, no
 * longer about the button Operator meant.
 */
import type { Area, CaptureMark, MarkColor, MarkKind, MarkSize, Spot } from "@/lib/api/article-captures";

export type Size = { width: number; height: number };
export type Look = { color: MarkColor; size: MarkSize };

/* The smallest mark and crop, so a stray click never makes one nobody can see. */
export const smallestMark = 20;
export const smallestCrop = 80;
/* The most marks and the longest label the server keeps. */
export const mostMarks = 20;
export const longestText = 60;

/* The measures of app/support/markup/shapes.go: a mark looks here the way readers will see it. */
export const frameRoom = 6;
export const halo = 1.5;
export const lineWidth = 4;
export const badge = 14;
export const textFont = 20;

export const colors: Record<MarkColor, string> = {
  red: "#e52e2e",
  orange: "#f08c00",
  green: "#16914a",
  blue: "#1f7cf0",
  black: "#1c1c1e",
};
export const sizes: Record<MarkSize, number> = { small: 0.75, medium: 1, large: 1.45 };

export const sizeOf = (mark: CaptureMark) => sizes[mark.size ?? "medium"];
export const between = (value: number, low: number, high: number) =>
  Math.min(Math.max(value, low), Math.max(low, high));

/* grown is an area with room added on every side, or taken away. */
export function grown(area: Area, by: number): Area {
  return { x: area.x - by, y: area.y - by, width: area.width + 2 * by, height: area.height + 2 * by };
}

/* spanned is the area between two points. */
export function spanned(a: Spot, b: Spot): Area {
  return { x: Math.min(a.x, b.x), y: Math.min(a.y, b.y), width: Math.abs(a.x - b.x), height: Math.abs(a.y - b.y) };
}

/* overlap is the part of an area inside another. */
export function overlap(area: Area, within: Area): Area {
  const x = Math.max(area.x, within.x);
  const y = Math.max(area.y, within.y);

  return {
    x,
    y,
    width: Math.max(Math.min(area.x + area.width, within.x + within.width) - x, 1),
    height: Math.max(Math.min(area.y + area.height, within.y + within.height) - y, 1),
  };
}

let pen: CanvasRenderingContext2D | null | undefined;

/* tag is a label's box: as wide as its words, measured in the font they are drawn in. */
export function tag(mark: CaptureMark): Area {
  const font = textFont * sizeOf(mark);
  const said = mark.text || " ";
  pen ??= document.createElement("canvas").getContext("2d");
  let width = said.length * font * 0.55;
  if (pen) {
    pen.font = `600 ${font}px "Inter Variable", sans-serif`;
    width = pen.measureText(said).width;
  }

  return { x: mark.x, y: mark.y, width: width + font * 1.1, height: font * 1.75 };
}

/* bounds is what a mark takes up in the picture as it is drawn. */
export function bounds(mark: CaptureMark): Area {
  switch (mark.kind) {
    case "arrow":
      return mark.from && mark.to ? spanned(mark.from, mark.to) : mark;
    case "number": {
      const radius = badge * sizeOf(mark);
      return mark.at ? grown({ ...mark.at, width: 0, height: 0 }, radius) : mark;
    }
    case "text":
      return tag(mark);
    case "box":
      return grown(mark, frameRoom);
    default:
      return { x: mark.x, y: mark.y, width: mark.width, height: mark.height };
  }
}

/* about makes a mark be about the place it is drawn at. */
function about(mark: CaptureMark): CaptureMark {
  const { x, y, width, height } = bounds(mark);

  return { ...mark, x, y, width: Math.max(width, 1), height: Math.max(height, 1) };
}

/* settled gives an arrow and a number a place when they came without one. */
export function settled(marks: CaptureMark[]): CaptureMark[] {
  return marks.map((mark) => {
    const middle = { x: mark.x + mark.width / 2, y: mark.y + mark.height / 2 };
    if (mark.kind === "number" && !mark.at) {
      return { ...mark, at: { x: Math.max(mark.x - 20, badge + 2), y: middle.y } };
    }
    if (mark.kind === "arrow" && !(mark.from && mark.to)) {
      const to = { x: middle.x, y: mark.y + mark.height + frameRoom };
      return { ...mark, to, from: { x: to.x + 50, y: to.y + 80 } };
    }
    return mark;
  });
}

/* numbered gives the numbers 1, 2, 3 in the order they stand. */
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

/* added puts a new mark on the picture, or nothing when it is full. */
export function added(marks: CaptureMark[], mark: CaptureMark): CaptureMark[] {
  return marks.length >= mostMarks ? marks : numbered([...marks, mark]);
}

export function without(marks: CaptureMark[], index: number): CaptureMark[] {
  return numbered(marks.filter((_, i) => i !== index));
}

const shifted = (spot: Spot | undefined, by: Spot) => spot && { x: spot.x + by.x, y: spot.y + by.y };

/* moved shifts a mark without letting it leave the picture. */
export function moved(mark: CaptureMark, by: Spot, size: Size): CaptureMark {
  const at = bounds(mark);
  const x = between(at.x + by.x, 0, size.width - at.width) - at.x;
  const y = between(at.y + by.y, 0, size.height - at.height) - at.y;
  const next = { ...mark, x: mark.x + x, y: mark.y + y };
  if (mark.kind === "arrow") {
    return about({ ...next, from: shifted(mark.from, { x, y }), to: shifted(mark.to, { x, y }) });
  }

  return mark.kind === "number" ? about({ ...next, at: shifted(mark.at, { x, y }) }) : next;
}

/* aimed moves one end of an arrow; straight keeps it on the nearest eighth of a turn. */
export function aimed(mark: CaptureMark, end: "from" | "to", spot: Spot, straight = false): CaptureMark {
  const other = (end === "from" ? mark.to : mark.from) ?? spot;
  let at = spot;
  if (straight) {
    const eighth = Math.PI / 4;
    const turn = Math.round(Math.atan2(spot.y - other.y, spot.x - other.x) / eighth) * eighth;
    const length = Math.hypot(spot.x - other.x, spot.y - other.y);
    at = { x: other.x + length * Math.cos(turn), y: other.y + length * Math.sin(turn) };
  }

  return about({ ...mark, [end]: at });
}

/* shaped gives a frame or a blur the outline it was drawn or pulled to. */
export function shaped(mark: CaptureMark, outline: Area): CaptureMark {
  return { ...mark, ...(mark.kind === "box" ? grown(outline, -frameRoom) : outline) };
}

/* A corner or a side that can be pulled, by the compass. */
export type Handle = "nw" | "n" | "ne" | "e" | "se" | "s" | "sw" | "w";
export const handles: Handle[] = ["nw", "n", "ne", "e", "se", "s", "sw", "w"];

/* spotOf is where a handle sits on an area. */
export function spotOf(handle: Handle, { x, y, width, height }: Area): Spot {
  const along = (low: string, high: string) => (handle.includes(low) ? 0 : handle.includes(high) ? 1 : 0.5);

  return { x: x + width * along("w", "e"), y: y + height * along("n", "s") };
}

/* pulled moves the sides a handle holds to where the pointer is, never past the opposite ones. */
export function pulled(area: Area, handle: Handle, to: Spot, size: Size, smallest = smallestMark): Area {
  let [left, top, right, bottom] = [area.x, area.y, area.x + area.width, area.y + area.height];
  if (handle.includes("w")) {
    left = between(to.x, 0, right - smallest);
  }
  if (handle.includes("e")) {
    right = Math.max(Math.min(to.x, size.width), left + smallest);
  }
  if (handle.includes("n")) {
    top = between(to.y, 0, bottom - smallest);
  }
  if (handle.includes("s")) {
    bottom = Math.max(Math.min(to.y, size.height), top + smallest);
  }

  return { x: left, y: top, width: right - left, height: bottom - top };
}

/* cropped pulls the crop, in a fixed shape when there is a ratio of width to height. */
export function cropped(crop: Area, handle: Handle, to: Spot, size: Size, ratio: number | null): Area {
  const free = pulled(crop, handle, to, size, smallestCrop);
  if (!ratio) {
    return free;
  }
  const west = handle.includes("w");
  const north = handle.includes("n");
  const right = crop.x + crop.width;
  const bottom = crop.y + crop.height;
  const wanted = handle === "n" || handle === "s" ? free.height * ratio : free.width;
  const width = Math.min(wanted, west ? right : size.width - crop.x, (north ? bottom : size.height - crop.y) * ratio);
  const height = width / ratio;

  return { x: west ? right - width : crop.x, y: north ? bottom - height : crop.y, width, height };
}

/* inShape is the largest part of a crop with a ratio, around its middle. */
export function inShape(crop: Area, ratio: number): Area {
  const width = Math.min(crop.width, crop.height * ratio);
  const height = width / ratio;

  return { x: crop.x + (crop.width - width) / 2, y: crop.y + (crop.height - height) / 2, width, height };
}

/* The most a button can be larger than its own words, for a click on the words to mean the button. */
const mostRoomAround = 3;

/*
 * elementAt is the thing on the page under a point: the smallest there,
 * or the button or tag that holds it when it is only that one's words.
 */
export function elementAt(elements: Area[], { x, y }: Spot): Area | null {
  const under = elements
    .filter((e) => x >= e.x && y >= e.y && x <= e.x + e.width && y <= e.y + e.height)
    .sort((a, b) => a.width * a.height - b.width * b.height);

  return under.reduce<Area | null>(
    (best, e) =>
      best === null || (holds(e, best) && e.width * e.height <= best.width * best.height * mostRoomAround) ? e : best,
    null,
  );
}

const holds = (outer: Area, inner: Area) =>
  outer.x <= inner.x &&
  outer.y <= inner.y &&
  outer.x + outer.width >= inner.x + inner.width &&
  outer.y + outer.height >= inner.y + inner.height;

const layers = ["blur", "box", "arrow", "number", "text"];

/* layered is the marks in the order they are drawn, each with its place in the list. */
export function layered(marks: CaptureMark[]): { mark: CaptureMark; index: number }[] {
  return marks
    .map((mark, index) => ({ mark, index }))
    .sort((a, b) => layers.indexOf(a.mark.kind) - layers.indexOf(b.mark.kind));
}

export const kindNames: Record<MarkKind, string> = {
  arrow: "Arrow",
  box: "Frame",
  number: "Number",
  blur: "Blur",
  text: "Text",
};

export function markName(mark: CaptureMark): string {
  if (mark.kind === "text" && mark.text) {
    return `Text: ${mark.text}`;
  }

  return mark.kind === "number" ? `Number ${mark.number}` : kindNames[mark.kind];
}
