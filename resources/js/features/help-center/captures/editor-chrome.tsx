/*
 * The bars around the picture in the marker editor. They are dark in
 * every theme, so the picture is the brightest thing on the screen.
 */
import {
  type RemixiconComponentType,
  RiAddLine,
  RiArrowGoBackLine,
  RiArrowGoForwardLine,
  RiCloseLine,
  RiEyeLine,
  RiSubtractLine,
} from "@remixicon/react";
import type { ComponentProps } from "react";

import { Button } from "@/components/base/buttons/button";
import type { Area } from "@/lib/api/article-captures";
import { cx } from "@/utils/cx";

import { type Tool, tools } from "./editor-tools";
import { inShape, type Size } from "./marks";

const ring = "outline-none focus-visible:ring-2 focus-visible:ring-blue-400";
const apple = /Mac|iPhone|iPad/.test(globalThis.navigator?.userAgent ?? "");
/* keysOf writes a shortcut with the keys the teammate's computer has. */
const keysOf = (shortcut: string) =>
  apple ? shortcut : shortcut.replace("⇧⌘", "Ctrl Shift ").replace("⌘", "Ctrl ").replace("⌫", "Del");

function Tip({ label, shortcut, side }: { label: string; shortcut?: string; side: "top" | "bottom" }) {
  return (
    <span
      aria-hidden
      className={cx(
        "pointer-events-none absolute left-1/2 z-20 flex -translate-x-1/2 gap-2 rounded-lg bg-white px-2 py-1 text-caption-medium whitespace-nowrap text-neutral-900 opacity-0 shadow-lg transition-opacity [@media(hover:hover)]:group-hover:opacity-100 [@media(hover:hover)]:group-hover:delay-300",
        side === "top" ? "bottom-full mb-2" : "top-full mt-2",
      )}
    >
      {label}
      {shortcut ? <span className="text-neutral-500">{keysOf(shortcut)}</span> : null}
    </span>
  );
}

export function IconButton({
  label,
  shortcut,
  icon: Icon,
  tip = "bottom",
  ...props
}: {
  label: string;
  shortcut?: string;
  icon: RemixiconComponentType;
  tip?: "top" | "bottom";
} & Omit<ComponentProps<"button">, "className" | "children">) {
  return (
    <button
      type="button"
      aria-label={label}
      {...props}
      className={cx(
        "group relative grid size-9 shrink-0 cursor-pointer place-items-center rounded-lg text-neutral-300 hover:bg-white/10 hover:text-white active:scale-95 disabled:cursor-default disabled:bg-transparent disabled:text-neutral-600",
        ring,
      )}
    >
      <Icon aria-hidden className="size-5" />
      {props.disabled ? null : <Tip label={label} shortcut={shortcut} side={tip} />}
    </button>
  );
}

export function TopBar({
  title,
  view,
  zoom,
  undo,
  redo,
  saving,
  ready,
  onUndo,
  onRedo,
  onZoom,
  onOriginal,
  onClose,
  onDone,
}: {
  title: string;
  view: Size;
  /* How large the picture is shown, 1 being its own size. */
  zoom: number;
  undo: boolean;
  redo: boolean;
  saving: boolean;
  ready: boolean;
  onUndo: () => void;
  onRedo: () => void;
  /* 1 zooms in, -1 out, and 0 shows all of it. */
  onZoom: (step: number) => void;
  onOriginal: (shown: boolean) => void;
  onClose: () => void;
  onDone: () => void;
}) {
  const line = <span aria-hidden className="mx-1.5 h-5 w-px bg-white/15 max-sm:hidden" />;

  return (
    <header className="absolute inset-x-0 top-0 z-10 flex h-16 items-center gap-1 px-4 max-sm:px-2">
      <IconButton label="Close" shortcut="Esc" icon={RiCloseLine} onClick={onClose} disabled={saving} />
      <div className="min-w-0 flex-1 pl-1.5">
        <p className="truncate text-body-medium text-white">{title}</p>
        <p className="text-caption-regular text-neutral-400 max-sm:hidden">
          {Math.round(view.width)} × {Math.round(view.height)}
        </p>
      </div>
      <IconButton label="Undo" shortcut="⌘Z" icon={RiArrowGoBackLine} onClick={onUndo} disabled={!undo || saving} />
      <IconButton label="Redo" shortcut="⇧⌘Z" icon={RiArrowGoForwardLine} onClick={onRedo} disabled={!redo || saving} />
      {line}
      <div className="flex items-center max-sm:hidden">
        <IconButton label="Zoom out" shortcut="-" icon={RiSubtractLine} onClick={() => onZoom(-1)} />
        <button
          type="button"
          aria-label="Fit to screen"
          onClick={() => onZoom(0)}
          className={cx(
            "group relative h-9 min-w-13 cursor-pointer rounded-lg text-body-2-regular text-neutral-300 tabular-nums hover:bg-white/10 hover:text-white",
            ring,
          )}
        >
          {Math.round(zoom * 100)}%
          <Tip label="Fit to screen" shortcut="0" side="bottom" />
        </button>
        <IconButton label="Zoom in" shortcut="+" icon={RiAddLine} onClick={() => onZoom(1)} />
      </div>
      {line}
      <span className="mr-2 max-sm:hidden">
        <IconButton
          label="Hold to see the original"
          icon={RiEyeLine}
          onPointerDown={() => onOriginal(true)}
          onPointerUp={() => onOriginal(false)}
          onPointerLeave={() => onOriginal(false)}
          onKeyDown={(event) => event.key === "Enter" && onOriginal(true)}
          onKeyUp={() => onOriginal(false)}
          onBlur={() => onOriginal(false)}
        />
      </span>
      <Button loading={saving} disabled={!ready} onClick={onDone}>
        Done
      </Button>
    </header>
  );
}

const dock = "flex items-center gap-0.5 rounded-2xl bg-neutral-900 p-1.5 shadow-2xl ring-1 ring-white/10";

function ToolDock({ tool, onTool }: { tool: Tool; onTool: (tool: Tool) => void }) {
  return (
    <div role="toolbar" aria-label="Tools" className={dock}>
      {tools.map(({ id, label, key, icon: Icon }) => (
        <button
          key={id}
          type="button"
          aria-label={label}
          aria-pressed={tool === id}
          onClick={() => onTool(id)}
          className={cx(
            "group relative flex h-13 w-15 cursor-pointer flex-col items-center justify-center gap-0.5 rounded-xl text-caption-medium text-neutral-300 hover:bg-white/10 hover:text-white aria-pressed:bg-white aria-pressed:text-neutral-900 max-sm:h-11 max-sm:w-11",
            ring,
            id === "crop" && "ml-3 before:absolute before:-left-2 before:h-7 before:w-px before:bg-white/15",
          )}
        >
          <Icon aria-hidden className="size-5" />
          <span className="max-sm:hidden">{label}</span>
          <Tip label={label} shortcut={key} side="top" />
        </button>
      ))}
    </div>
  );
}

const shapes: { label: string; ratio: number | null }[] = [
  { label: "Free", ratio: null },
  { label: "16:9", ratio: 16 / 9 },
  { label: "4:3", ratio: 4 / 3 },
  { label: "1:1", ratio: 1 },
];

function CropDock({
  crop,
  size,
  ratio,
  onRatio,
  onCrop,
  onApply,
}: {
  crop: Area;
  size: Size;
  ratio: number | null;
  onRatio: (ratio: number | null) => void;
  onCrop: (crop: Area) => void;
  onApply: () => void;
}) {
  const item = cx(
    "h-10 cursor-pointer rounded-lg px-3 text-body-2-medium text-neutral-300 hover:bg-white/10 hover:text-white aria-pressed:bg-white/15 aria-pressed:text-white max-sm:px-2",
    ring,
  );

  return (
    <div role="toolbar" aria-label="Crop" className={dock}>
      {shapes.map((shape) => (
        <button
          key={shape.label}
          type="button"
          aria-pressed={ratio === shape.ratio}
          onClick={() => {
            onRatio(shape.ratio);
            if (shape.ratio) {
              onCrop(inShape(crop, shape.ratio));
            }
          }}
          className={item}
        >
          {shape.label}
        </button>
      ))}
      <span aria-hidden className="mx-1 h-5 w-px bg-white/15" />
      <button
        type="button"
        onClick={() => {
          onRatio(null);
          onCrop({ x: 0, y: 0, ...size });
        }}
        className={item}
      >
        Reset
      </button>
      <span className="ml-1">
        <Button onClick={onApply}>Apply</Button>
      </span>
    </div>
  );
}

export function BottomBar({
  tool,
  full,
  onTool,
  ...crop
}: { tool: Tool; full: boolean; onTool: (tool: Tool) => void } & ComponentProps<typeof CropDock>) {
  const hint = full ? "A picture holds 20 marks. Delete one to add another." : tools.find((t) => t.id === tool)?.hint;

  return (
    <div className="pointer-events-none absolute inset-x-0 bottom-0 z-10 flex h-29 flex-col items-center justify-center gap-2 px-2 *:pointer-events-auto">
      <p aria-live="polite" className="text-center text-body-2-regular text-neutral-400 max-sm:text-caption-regular">
        {hint}
      </p>
      {tool === "crop" ? <CropDock {...crop} /> : <ToolDock tool={tool} onTool={onTool} />}
    </div>
  );
}

/* Leaving asks before it throws away changes. */
export function LeaveQuestion({ onStay, onLeave }: { onStay: () => void; onLeave: () => void }) {
  return (
    <div
      role="alertdialog"
      aria-label="Discard your changes?"
      className="absolute top-15 left-4 z-20 w-68 rounded-2xl bg-white p-4 text-neutral-900 shadow-2xl"
    >
      <p className="mb-3 text-body-medium">Discard your changes?</p>
      <div className="flex gap-2">
        {/* biome-ignore lint/a11y/noAutofocus: the question takes the keyboard, on the answer that loses nothing */}
        <button type="button" autoFocus onClick={onStay} className={cx(answer, "bg-neutral-100 hover:bg-neutral-200")}>
          Keep editing
        </button>
        <button type="button" onClick={onLeave} className={cx(answer, "bg-red-600 text-white hover:bg-red-700")}>
          Discard
        </button>
      </div>
    </div>
  );
}

const answer = cx("h-9 flex-1 cursor-pointer rounded-lg text-body-2-medium", ring);
