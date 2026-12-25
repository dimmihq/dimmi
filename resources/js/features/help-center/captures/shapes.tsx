/*
 * A mark as readers will see it. The server draws the saved picture from
 * the same shapes and measures, in app/support/markup/shapes.go: change
 * one and change the other.
 */
import { memo, useId } from "react";

import type { Area, CaptureMark, Spot } from "@/lib/api/article-captures";

import { badge, bounds, colors, halo, lineWidth, type Size, sizeOf, tag, textFont } from "./marks";

const cornerRadius = 10;

/* arrowPath is an arrow that widens from its tail to its head. */
function arrowPath(from: Spot, to: Spot, size: number): string {
  const length = Math.max(Math.hypot(to.x - from.x, to.y - from.y), 1);
  const ahead = { x: (to.x - from.x) / length, y: (to.y - from.y) / length };
  const at = (along: number, across: number) =>
    `${from.x + ahead.x * along - ahead.y * across} ${from.y + ahead.y * along + ahead.x * across}`;
  const neck = length - Math.min(26 * size, length * 0.7);

  return `M${[
    at(0, -1.2 * size),
    at(neck + 3, -3.6 * size),
    at(neck - 1, -11.5 * size),
    at(length, 0),
    at(neck - 1, 11.5 * size),
    at(neck + 3, 3.6 * size),
    at(0, 1.2 * size),
  ].join("L")}Z`;
}

/* The line of a frame stays inside the picture's edge, as it does in the saved picture. */
function FrameShape({ mark, view }: { mark: CaptureMark; view: Area }) {
  const line = lineWidth * sizeOf(mark);
  const edge = line / 2 + halo;
  const outline = bounds(mark);
  const x = Math.max(outline.x, view.x + edge);
  const y = Math.max(outline.y, view.y + edge);
  const place = {
    x,
    y,
    width: Math.max(Math.min(outline.x + outline.width, view.x + view.width - edge) - x, 0),
    height: Math.max(Math.min(outline.y + outline.height, view.y + view.height - edge) - y, 0),
    rx: cornerRadius,
    fill: "none",
  };

  return (
    <>
      <rect {...place} stroke="white" strokeWidth={line + 2 * halo} />
      <rect {...place} stroke={colors[mark.color ?? "red"]} strokeWidth={line} />
    </>
  );
}

function TextShape({ mark }: { mark: CaptureMark }) {
  const font = textFont * sizeOf(mark);
  const { x, y, width, height } = tag(mark);

  return (
    <>
      <rect
        x={x - halo}
        y={y - halo}
        width={width + 2 * halo}
        height={height + 2 * halo}
        rx={font * 0.42 + halo}
        fill="white"
      />
      <rect {...{ x, y, width, height }} rx={font * 0.42} fill={colors[mark.color ?? "red"]} />
      <text x={x + font * 0.55} y={y + font * 1.23} fontSize={font} fontWeight={600} fill="white">
        {mark.text}
      </text>
    </>
  );
}

export const MarkShape = memo(function MarkShape({
  mark,
  view,
  size,
  blurred,
}: {
  mark: CaptureMark;
  /* The part of the picture readers see. */
  view: Area;
  size: Size;
  /* The whole picture blurred, which shows through where a blur is. */
  blurred: string | null;
}) {
  const clip = useId();
  const scale = sizeOf(mark);
  const color = colors[mark.color ?? "red"];
  if (mark.kind === "blur") {
    const { x, y, width, height } = mark;
    return blurred ? (
      <>
        <clipPath id={clip}>
          <rect {...{ x, y, width, height }} />
        </clipPath>
        <image
          href={blurred}
          width={size.width}
          height={size.height}
          preserveAspectRatio="none"
          clipPath={`url(#${clip})`}
        />
      </>
    ) : (
      <rect {...{ x, y, width, height }} fill="#8a8a8e" />
    );
  }
  if (mark.kind === "box") {
    return <FrameShape mark={mark} view={view} />;
  }
  if (mark.kind === "text") {
    return <TextShape mark={mark} />;
  }
  if (mark.kind === "number" && mark.at) {
    return (
      <>
        <circle cx={mark.at.x} cy={mark.at.y} r={badge * scale + halo} fill="white" />
        <circle cx={mark.at.x} cy={mark.at.y} r={badge * scale} fill={color} />
        <text
          x={mark.at.x}
          y={mark.at.y + 15 * scale * 0.36}
          textAnchor="middle"
          fontSize={15 * scale}
          fontWeight={600}
          fill="white"
        >
          {mark.number}
        </text>
      </>
    );
  }
  if (mark.kind === "arrow" && mark.from && mark.to) {
    return (
      <path
        d={arrowPath(mark.from, mark.to, scale)}
        fill={color}
        stroke="white"
        strokeWidth={2 * halo}
        strokeLinejoin="round"
        paintOrder="stroke"
      />
    );
  }

  return null;
});
