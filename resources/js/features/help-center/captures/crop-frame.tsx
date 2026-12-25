/*
 * The crop on the picture: what readers will not see is dimmed, and each
 * side and corner can be pulled. Thirds show while it is being changed.
 */
import type { Area } from "@/lib/api/article-captures";

import { type Handle, handles, type Size, spotOf } from "./marks";

const cursors = { nw: "nwse", se: "nwse", ne: "nesw", sw: "nesw", n: "ns", s: "ns", e: "ew", w: "ew" };

/* bracket is the thick line that shows a side or a corner can be pulled. */
function bracket(name: Handle, { x, y }: { x: number; y: number }, long: number): string {
  if (name.length === 1) {
    return name === "n" || name === "s" ? `M${x - long / 2} ${y}h${long}` : `M${x} ${y - long / 2}v${long}`;
  }
  const right = name.includes("w") ? long : -long;
  const down = name.includes("n") ? long : -long;

  return `M${x + right} ${y}H${x}V${y + down}`;
}

export function CropFrame({ crop, size, px, busy }: { crop: Area; size: Size; px: number; busy: boolean }) {
  const { x, y, width, height } = crop;
  const said = `${Math.round(width)} × ${Math.round(height)}`;
  const tag = (said.length * 7 + 18) * px;

  return (
    <>
      <path
        fillRule="evenodd"
        d={`M0 0H${size.width}V${size.height}H0ZM${x} ${y}h${width}v${height}h${-width}Z`}
        className="fill-neutral-950/70"
        pointerEvents="none"
      />
      <rect
        {...{ x, y, width, height }}
        data-handle="move"
        className="cursor-move"
        fill="transparent"
        stroke="white"
        strokeWidth={1.5 * px}
      />
      {busy
        ? [1, 2].map((third) => (
            <path
              key={third}
              d={`M${x + (width * third) / 3} ${y}v${height}M${x} ${y + (height * third) / 3}h${width}`}
              stroke="white"
              strokeOpacity={0.45}
              strokeWidth={px}
              pointerEvents="none"
            />
          ))
        : null}
      {handles.map((name) => {
        const at = spotOf(name, crop);
        return (
          <g key={name} data-handle={name} style={{ cursor: `${cursors[name]}-resize` }}>
            <circle cx={at.x} cy={at.y} r={20 * px} fill="transparent" />
            <path
              d={bracket(name, at, 22 * px)}
              fill="none"
              stroke="white"
              strokeWidth={4.5 * px}
              strokeLinecap="round"
              strokeLinejoin="round"
            />
          </g>
        );
      })}
      <g pointerEvents="none" transform={`translate(${x + width / 2} ${y + height / 2})`}>
        <rect x={-tag / 2} y={-13 * px} width={tag} height={26 * px} rx={8 * px} className="fill-neutral-950/80" />
        <text textAnchor="middle" y={4.5 * px} fontSize={12.5 * px} fontWeight={550} fill="white">
          {said}
        </text>
      </g>
    </>
  );
}
