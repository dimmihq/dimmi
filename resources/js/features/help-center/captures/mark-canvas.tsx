/*
 * The picture in the marker editor, with its marks on top. The lower
 * drawing is what readers will see. The upper one has what only the
 * teammate sees: what can be clicked, the handles of the picked mark and
 * the crop. Every mark is a button, so the keyboard reaches it too.
 */
import type { RefObject } from "react";

import type { Area, CaptureMark } from "@/lib/api/article-captures";
import { cx } from "@/utils/cx";

import { CropFrame } from "./crop-frame";
import { isDrawing, type Tool } from "./editor-tools";
import { bounds, grown, handles, layered, markName, type Size, spotOf } from "./marks";
import { MarkShape } from "./shapes";
import type { useGestures } from "./use-gestures";

const accent = "#3392ff";
const cursors = { nw: "nwse", se: "nwse", ne: "nesw", sw: "nesw", n: "ns", s: "ns", e: "ew", w: "ew" };

function Handle({ name, x, y, px, cursor }: { name: string; x: number; y: number; px: number; cursor: string }) {
  return (
    <g data-handle={name} style={{ cursor }}>
      <circle cx={x} cy={y} r={14 * px} fill="transparent" />
      <circle cx={x} cy={y} r={5.5 * px} fill="white" stroke={accent} strokeWidth={2 * px} />
    </g>
  );
}

/* Picked shows what of the picked mark can be pulled. */
function Picked({ mark, px }: { mark: CaptureMark; px: number }) {
  if (mark.kind === "arrow" && mark.from && mark.to) {
    return (
      <>
        <Handle name="from" {...mark.from} px={px} cursor="grab" />
        <Handle name="to" {...mark.to} px={px} cursor="grab" />
      </>
    );
  }
  const outline = bounds(mark);
  const pulls = mark.kind === "box" || mark.kind === "blur";
  const { x, y, width, height } = pulls ? outline : grown(outline, 4 * px);
  /* The sides get a handle only where it is clear of the corners. */
  const roomy = (name: string) => name.length === 2 || (/[ns]/.test(name) ? width : height) / px > 54;

  return (
    <>
      {mark.kind === "box" ? null : (
        <rect
          {...{ x, y, width, height }}
          rx={pulls ? 0 : 6 * px}
          fill="none"
          stroke={accent}
          strokeWidth={2 * px}
          pointerEvents="none"
        />
      )}
      {pulls
        ? handles
            .filter(roomy)
            .map((name) => (
              <Handle key={name} name={name} {...spotOf(name, outline)} px={px} cursor={`${cursors[name]}-resize`} />
            ))
        : null}
    </>
  );
}

/* Grip is the part of a mark that takes a click: all of it, or only a frame's line while a tool is picked. */
function Grip({
  mark,
  index,
  picked,
  hollow,
  px,
  onPick,
}: {
  mark: CaptureMark;
  index: number;
  picked: boolean;
  hollow: boolean;
  px: number;
  onPick: (index: number) => void;
}) {
  const { x, y, width, height } = bounds(mark);

  return (
    // biome-ignore lint/a11y/useSemanticElements: a button cannot be drawn inside a picture
    <g
      role="button"
      tabIndex={0}
      aria-label={markName(mark)}
      aria-pressed={picked}
      data-mark={index}
      className="cursor-move outline-none"
      onFocus={(event) => {
        if (event.currentTarget.matches(":focus-visible")) {
          onPick(index);
        }
      }}
    >
      {mark.kind === "arrow" && mark.from && mark.to ? (
        <line
          x1={mark.from.x}
          y1={mark.from.y}
          x2={mark.to.x}
          y2={mark.to.y}
          stroke="transparent"
          strokeWidth={Math.max(26, 18 * px)}
          strokeLinecap="round"
        />
      ) : (
        <rect
          {...{ x, y, width, height }}
          fill="transparent"
          stroke="transparent"
          strokeWidth={14 * px}
          pointerEvents={hollow && mark.kind === "box" ? "stroke" : "all"}
        />
      )}
    </g>
  );
}

export function MarkCanvas({
  image,
  waiting,
  blurred,
  size,
  view,
  scale,
  marks,
  crop,
  tool,
  picked,
  writing,
  original,
  panning,
  gestures,
  svg,
  onPick,
}: {
  /* The clean picture, null until it is there. */
  image: string | null;
  /* The picture as readers see it now, shown until then. */
  waiting: string;
  blurred: string | null;
  size: Size;
  /* The part of the picture on the stage. */
  view: Area;
  scale: number;
  marks: CaptureMark[];
  crop: Area | null;
  tool: Tool;
  picked: number | null;
  /* The label being typed, which is shown in a field instead. */
  writing: number | null;
  /* True while the teammate looks at the picture without its marks. */
  original: boolean;
  panning: boolean;
  gestures: ReturnType<typeof useGestures>;
  svg: RefObject<SVGSVGElement | null>;
  onPick: (index: number) => void;
}) {
  const box = `${view.x} ${view.y} ${view.width} ${view.height}`;
  const px = 1 / scale;
  const whole = { x: 0, y: 0, ...size };
  const chosen = picked === null || gestures.busy || writing !== null ? undefined : marks[picked];
  if (!image) {
    return <img src={waiting} alt="" className="size-full rounded-lg" />;
  }

  return (
    <>
      <svg viewBox={box} aria-hidden className="absolute inset-0 size-full rounded-lg font-sans">
        <image href={image} width={size.width} height={size.height} preserveAspectRatio="none" />
        {original
          ? null
          : layered(marks).map(({ mark, index }) =>
              index === writing ? null : (
                <MarkShape key={index} mark={mark} view={crop ?? whole} size={size} blurred={blurred} />
              ),
            )}
      </svg>
      {/* biome-ignore lint/a11y/useSemanticElements: a picture with buttons on it is no form group */}
      <svg
        ref={svg}
        viewBox={box}
        role="group"
        aria-label="Screenshot"
        className={cx(
          "absolute inset-0 size-full touch-none overflow-visible select-none",
          panning ? "cursor-grab" : isDrawing(tool) ? "cursor-crosshair" : null,
        )}
        {...gestures.handlers}
      >
        <rect {...whole} fill="transparent" />
        {tool === "crop" ? (
          <CropFrame crop={crop ?? whole} size={size} px={px} busy={gestures.busy} />
        ) : (
          <>
            {layered(marks).map(({ mark, index }) => (
              <Grip
                key={index}
                mark={mark}
                index={index}
                picked={index === picked}
                hollow={isDrawing(tool)}
                px={px}
                onPick={onPick}
              />
            ))}
            {gestures.hover ? (
              <rect
                {...gestures.hover}
                rx={7}
                fill={accent}
                fillOpacity={0.14}
                stroke={accent}
                strokeWidth={2 * px}
                strokeDasharray={`${6 * px} ${4 * px}`}
                pointerEvents="none"
                data-testid="hovered"
              />
            ) : null}
            {gestures.guides.map((guide) =>
              "x" in guide ? (
                <line key="x" x1={guide.x} x2={guide.x} y1={0} y2={size.height} stroke={accent} strokeWidth={px} />
              ) : (
                <line key="y" y1={guide.y} y2={guide.y} x1={0} x2={size.width} stroke={accent} strokeWidth={px} />
              ),
            )}
            {chosen && !original ? <Picked mark={chosen} px={px} /> : null}
          </>
        )}
      </svg>
    </>
  );
}
