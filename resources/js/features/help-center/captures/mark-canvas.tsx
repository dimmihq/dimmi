/*
 * The picture a teammate places marks on. Dragging on an empty spot
 * draws the picked kind of mark, dragging a mark moves it, and its
 * corner resizes it. With the keyboard, Tab goes from mark to mark, the
 * arrow keys move one and Backspace removes it. The marks look the way
 * readers will see them, apart from an arrow or a number, whose exact
 * spot beside its area is picked when the picture is saved, where it
 * covers the least.
 */
import { type KeyboardEvent, type PointerEvent as ReactPointerEvent, useRef, useState } from "react";

import type { Area, CaptureMark, MarkKind } from "@/lib/api/article-captures";
import { cx } from "@/utils/cx";

import { drawn, fitted, markName, moved, type Point, resized, type Size, smallestCrop } from "./marks";

const red = "#e52e2e";

/*
 * Look is a mark as it is drawn, without what makes it movable.
 */
function Look({ mark }: { mark: CaptureMark }) {
  const { x, y, width, height } = mark;
  if (mark.kind === "blur") {
    return <rect {...{ x, y, width, height }} rx={3} className="fill-black/55 stroke-white/70" />;
  }
  if (mark.kind === "box") {
    return (
      <rect
        x={x - 6}
        y={y - 6}
        width={width + 12}
        height={height + 12}
        rx={8}
        fill="none"
        stroke={red}
        strokeWidth={3}
      />
    );
  }
  if (mark.kind === "number") {
    return (
      <g>
        <circle cx={x - 20} cy={y + height / 2} r={14} fill={red} stroke="white" strokeWidth={1.5} />
        <text
          x={x - 20}
          y={y + height / 2 + 5.5}
          textAnchor="middle"
          fontSize={16}
          fontWeight={600}
          fill="white"
          className="select-none"
        >
          {mark.number}
        </text>
      </g>
    );
  }
  const tip = { x: x + width / 2, y: y + height + 6 };

  return (
    <g stroke={red} strokeWidth={4} fill={red}>
      <line x1={tip.x + 6} y1={tip.y + 13} x2={tip.x + 30} y2={tip.y + 66} />
      <path strokeWidth={0} d={`M${tip.x} ${tip.y} l17 11 l-17 8 z`} />
    </g>
  );
}

type Drag = { from: Point; do: "draw" | "move" | "resize"; index: number; start?: CaptureMark };

export function MarkCanvas({
  image,
  size,
  marks,
  crop,
  tool,
  picked,
  onPick,
  onDraw,
  onChange,
  onRemove,
}: {
  image: string;
  size: Size;
  marks: CaptureMark[];
  crop: Area | null;
  tool: MarkKind | "crop";
  picked: number | null;
  onPick: (index: number | null) => void;
  onDraw: (area: Area) => void;
  onChange: (index: number, mark: CaptureMark) => void;
  onRemove: (index: number) => void;
}) {
  const svg = useRef<SVGSVGElement | null>(null);
  const drag = useRef<Drag | null>(null);
  const [sketch, setSketch] = useState<Area | null>(null);

  const at = (event: { clientX: number; clientY: number }): Point => {
    const box = svg.current?.getBoundingClientRect();
    if (!box || box.width === 0) {
      return { x: 0, y: 0 };
    }

    return {
      x: ((event.clientX - box.left) / box.width) * size.width,
      y: ((event.clientY - box.top) / box.height) * size.height,
    };
  };
  const begin = (event: ReactPointerEvent, next: Omit<Drag, "from">) => {
    event.stopPropagation();
    svg.current?.setPointerCapture(event.pointerId);
    drag.current = { ...next, from: at(event) };
    onPick(next.do === "draw" ? null : next.index);
  };
  const go = (event: ReactPointerEvent) => {
    const d = drag.current;
    if (!d) {
      return;
    }
    const now = at(event);
    if (d.do === "draw") {
      setSketch(drawn(d.from, now, size));
    } else if (d.start) {
      const by = { x: now.x - d.from.x, y: now.y - d.from.y };
      onChange(d.index, d.do === "move" ? moved(d.start, by, size) : resized(d.start, by, size));
    }
  };
  const end = () => {
    if (drag.current?.do === "draw" && sketch) {
      onDraw(sketch);
    }
    drag.current = null;
    setSketch(null);
  };
  const press = (event: KeyboardEvent, index: number, mark: CaptureMark) => {
    const step = event.shiftKey ? 10 : 1;
    const ways: Record<string, Point> = {
      ArrowLeft: { x: -step, y: 0 },
      ArrowRight: { x: step, y: 0 },
      ArrowUp: { x: 0, y: -step },
      ArrowDown: { x: 0, y: step },
    };
    const way = ways[event.key];
    if (way) {
      event.preventDefault();
      onChange(index, moved(mark, way, size));
    } else if (event.key === "Backspace" || event.key === "Delete") {
      event.preventDefault();
      onRemove(index);
    }
  };
  const shown = tool === "crop" && sketch ? sketch : crop;
  const cropTooSmall = tool === "crop" && sketch && (sketch.width < smallestCrop || sketch.height < smallestCrop);

  return (
    // biome-ignore lint/a11y/useSemanticElements: a fieldset cannot hold a drawing's coordinates.
    <svg
      ref={svg}
      viewBox={`0 0 ${size.width} ${size.height}`}
      role="group"
      aria-label="Screenshot"
      onPointerDown={(event) => begin(event, { do: "draw", index: -1 })}
      onPointerMove={go}
      onPointerUp={end}
      onPointerCancel={end}
      style={fitted(size)}
      className="mx-auto block cursor-crosshair touch-none rounded-xl bg-background-tertiary-default select-none"
    >
      <title>Screenshot</title>
      <image href={image} width={size.width} height={size.height} />
      {marks.map((mark, index) => (
        // biome-ignore lint/suspicious/noArrayIndexKey: a mark has no id, and its place in the list is what names it.
        <g key={index}>
          <Look mark={mark} />
          {/* biome-ignore lint/a11y/useSemanticElements: a button cannot be drawn inside a picture. */}
          <rect
            role="button"
            tabIndex={0}
            aria-label={markName(mark)}
            aria-pressed={picked === index}
            x={mark.x}
            y={mark.y}
            width={mark.width}
            height={mark.height}
            fill="transparent"
            strokeDasharray="5 4"
            onFocus={() => onPick(index)}
            onKeyDown={(event) => press(event, index, mark)}
            onPointerDown={(event) => begin(event, { do: "move", index, start: mark })}
            className={cx(
              "cursor-move outline-none",
              picked === index ? "stroke-accent-600 stroke-2" : "stroke-transparent hover:stroke-accent-600",
            )}
          />
          {picked === index ? (
            <circle
              data-mark-corner=""
              cx={mark.x + mark.width}
              cy={mark.y + mark.height}
              r={7}
              onPointerDown={(event) => begin(event, { do: "resize", index, start: mark })}
              className="cursor-nwse-resize fill-accent-600 stroke-white stroke-2"
            />
          ) : null}
        </g>
      ))}
      {shown ? (
        <path
          fillRule="evenodd"
          pointerEvents="none"
          className="fill-black/50"
          d={`M0 0H${size.width}V${size.height}H0Z M${shown.x} ${shown.y}h${shown.width}v${shown.height}h${-shown.width}Z`}
        />
      ) : null}
      {sketch && tool !== "crop" ? (
        <rect {...sketch} pointerEvents="none" fill="none" stroke={red} strokeWidth={2} strokeDasharray="5 4" />
      ) : null}
      {cropTooSmall ? <rect {...sketch} pointerEvents="none" fill="none" stroke={red} strokeWidth={2} /> : null}
    </svg>
  );
}
