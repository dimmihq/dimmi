/*
 * The small bar beside the picked mark: its color and size, a copy of it
 * and taking it away. It keeps off the mark and inside the window.
 */
import { RiDeleteBinLine, RiFileCopyLine } from "@remixicon/react";
import { type RefObject, useLayoutEffect, useRef, useState } from "react";

import type { CaptureMark, MarkColor, MarkSize } from "@/lib/api/article-captures";
import { cx } from "@/utils/cx";

import { IconButton } from "./editor-chrome";
import { between, bounds, colors } from "./marks";

const colorNames: Record<MarkColor, string> = {
  red: "Red",
  orange: "Orange",
  green: "Green",
  blue: "Blue",
  black: "Black",
};
const sizeNames: Record<MarkSize, string> = { small: "Small", medium: "Medium", large: "Large" };
const thickness: Record<MarkSize, number> = { small: 2, medium: 4, large: 7 };
const ring = "outline-none focus-visible:ring-2 focus-visible:ring-blue-400";
const gap = 18;
/* What the bars at the top and the bottom of the editor take up. */
const above = 68;
const below = 120;

/* spotFor is where the bar goes: over the mark, or under it when there is no room or an arrow comes from below. */
function spotFor(mark: CaptureMark, svg: SVGSVGElement, bar: HTMLElement) {
  const screen = svg.getScreenCTM();
  if (!screen) {
    return null;
  }
  const { x, y, width, height } = bounds(mark);
  const start = new DOMPoint(x, y).matrixTransform(screen);
  const end = new DOMPoint(x + width, y + height).matrixTransform(screen);
  const { offsetWidth, offsetHeight } = bar;
  const fromBelow = mark.kind === "arrow" && (mark.from?.y ?? 0) > (mark.to?.y ?? 0);
  const over = start.y - gap - offsetHeight;
  const top = fromBelow || over < above ? end.y + gap : over;

  return {
    left: between((start.x + end.x - offsetWidth) / 2, 8, window.innerWidth - offsetWidth - 8),
    top: between(top, above, window.innerHeight - below - offsetHeight),
  };
}

export function MarkBar({
  mark,
  svg,
  scroller,
  onChange,
  onCopy,
  onRemove,
}: {
  mark: CaptureMark;
  svg: RefObject<SVGSVGElement | null>;
  scroller: RefObject<HTMLDivElement | null>;
  onChange: (look: { color?: MarkColor; size?: MarkSize }) => void;
  onCopy: () => void;
  onRemove: () => void;
}) {
  const bar = useRef<HTMLDivElement>(null);
  const [spot, setSpot] = useState<{ left: number; top: number } | null>(null);
  // Without a list of what it depends on: the stage can move under it for any reason.
  useLayoutEffect(() => {
    const place = () => {
      const next = svg.current && bar.current ? spotFor(mark, svg.current, bar.current) : null;
      setSpot((now) => (now?.left === next?.left && now?.top === next?.top ? now : next));
    };
    place();
    const pan = scroller.current;
    pan?.addEventListener("scroll", place);
    return () => pan?.removeEventListener("scroll", place);
  });

  return (
    <div
      ref={bar}
      role="toolbar"
      aria-label="Selected mark"
      style={spot ?? { visibility: "hidden" }}
      className="fixed z-10 flex items-center gap-0.5 rounded-xl bg-neutral-900 p-1 shadow-2xl ring-1 ring-white/12"
    >
      {mark.kind === "blur" ? null : (
        <>
          {(Object.keys(colors) as MarkColor[]).map((color) => (
            <button
              key={color}
              type="button"
              aria-label={colorNames[color]}
              aria-pressed={(mark.color ?? "red") === color}
              onClick={() => onChange({ color })}
              className={cx("group grid h-8 w-7 cursor-pointer place-items-center rounded-lg", ring)}
            >
              <span
                style={{ background: colors[color] }}
                className="size-4.5 rounded-full ring-1 ring-white/45 transition-transform ring-inset group-hover:scale-110 group-aria-pressed:outline-2 group-aria-pressed:outline-offset-2 group-aria-pressed:outline-white"
              />
            </button>
          ))}
          <span aria-hidden className="mx-1 h-5 w-px bg-white/15" />
          {(Object.keys(sizeNames) as MarkSize[]).map((size) => (
            <button
              key={size}
              type="button"
              aria-label={sizeNames[size]}
              aria-pressed={(mark.size ?? "medium") === size}
              onClick={() => onChange({ size })}
              className={cx(
                "grid size-8 cursor-pointer place-items-center rounded-lg text-neutral-400 hover:bg-white/10 hover:text-white aria-pressed:bg-white/15 aria-pressed:text-white",
                ring,
              )}
            >
              <span style={{ height: thickness[size] }} className="block w-3.5 rounded-full bg-current" />
            </button>
          ))}
          <span aria-hidden className="mx-1 h-5 w-px bg-white/15" />
        </>
      )}
      <IconButton label="Duplicate" shortcut="⌘D" icon={RiFileCopyLine} tip="top" onClick={onCopy} />
      <IconButton label="Delete" shortcut="⌫" icon={RiDeleteBinLine} tip="top" onClick={onRemove} />
    </div>
  );
}
