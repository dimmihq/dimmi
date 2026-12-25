/*
 * What the mouse, a pen or a finger does on the picture. Pressing on a
 * mark takes it, whatever tool is picked; pressing beside one with a tool
 * draws, and a click without a drag puts the mark on what is under it.
 */
import { type PointerEvent as ReactPointerEvent, type RefObject, useRef, useState } from "react";

import type { Area, CaptureMark, Spot } from "@/lib/api/article-captures";

import { type Drawing, isDrawing, type Tool } from "./editor-tools";
import {
  added,
  aimed,
  bounds,
  cropped,
  elementAt,
  grown,
  type Handle,
  type Look,
  mostMarks,
  moved,
  pulled,
  type Size,
  shaped,
  smallestMark,
  spanned,
} from "./marks";
import { type Guide, placed, roomOf, stuck } from "./placing";
import type { useMarking } from "./use-marking";

type Drag =
  | { do: "pan"; from: Spot; left: number; top: number }
  | { do: "move"; from: Spot; index: number; was: CaptureMark }
  | { do: "aim"; index: number; end: "from" | "to"; was: CaptureMark }
  | { do: "pull"; index: number; handle: Handle; was: CaptureMark }
  | { do: "crop"; from: Spot; handle: Handle | "move"; was: Area }
  | { do: "draw"; from: Spot; index: number | null };

type Options = {
  marking: ReturnType<typeof useMarking>;
  size: Size;
  view: Area;
  elements: Area[];
  tool: Tool;
  look: Look;
  ratio: number | null;
  /* How many screen pixels one of the picture's is. */
  scale: number;
  panning: boolean;
  picked: number | null;
  scroller: RefObject<HTMLDivElement | null>;
  onPick: (index: number | null) => void;
  onTool: (tool: Tool) => void;
  /* A label was put down and waits for its words. */
  onWrite: (index: number) => void;
};

/* spotOn is where in the picture a pointer is. */
function spotOn(svg: SVGSVGElement, event: { clientX: number; clientY: number }): Spot {
  const screen = svg.getScreenCTM();
  if (!screen) {
    return { x: 0, y: 0 };
  }
  const { x, y } = new DOMPoint(event.clientX, event.clientY).matrixTransform(screen.inverse());

  return { x, y };
}

/* squared is the second corner of a square drawn from the first. */
function squared(from: Spot, to: Spot): Spot {
  const side = Math.max(Math.abs(to.x - from.x), Math.abs(to.y - from.y));

  return { x: from.x + side * Math.sign(to.x - from.x), y: from.y + side * Math.sign(to.y - from.y) };
}

const reach = 7;

export function useGestures(options: Options) {
  const { marking, size, view, elements, tool, look, ratio, scale, panning, picked, scroller } = options;
  const { marks, crop } = marking;
  const drag = useRef<Drag | null>(null);
  /* A double click is two quick presses at one spot: pointer events do not count them. */
  const last = useRef({ time: 0, x: 0, y: 0 });
  const clicks = useRef(1);
  const [busy, setBusy] = useState(false);
  const [hover, setHover] = useState<Area | null>(null);
  const [guides, setGuides] = useState<Guide[]>([]);

  const change = (index: number, mark: CaptureMark) =>
    marking.show({ marks: marks.map((m, i) => (i === index ? mark : m)), crop });
  /* held is where the pointer is, on the edge of something close to it unless Alt is down. */
  const held = (spot: Spot, kind: string, free: boolean) => {
    const near = free ? { spot, guides: [] } : stuck(spot, elements, roomOf(kind), reach / scale);
    setGuides(near.guides);

    return near.spot;
  };

  /* grabbed is the drag of a handle of the picked mark. */
  const grabbed = (handle: string): Drag | null => {
    const was = picked === null ? undefined : marks[picked];
    if (!was || picked === null) {
      return null;
    }
    return handle === "from" || handle === "to"
      ? { do: "aim", index: picked, end: handle, was }
      : { do: "pull", index: picked, handle: handle as Handle, was };
  };
  /* taken is the drag of a mark that was pressed, or its words opened for typing by a double click. */
  const taken = (index: number, was: CaptureMark, at: Spot, clicks: number): Drag | null => {
    options.onPick(index);
    options.onTool("select");
    if (was.kind === "text" && clicks > 1) {
      options.onWrite(index);
      return null;
    }
    return { do: "move", from: at, index, was };
  };
  /* beside is the drag of a press where there is no mark. */
  const beside = (at: Spot): Drag | null => {
    options.onPick(null);

    return isDrawing(tool) ? { do: "draw", from: at, index: null } : null;
  };
  /* pressed is the drag a press starts, by what it landed on. */
  const pressed = (event: ReactPointerEvent<SVGSVGElement>, at: Spot): Drag | null => {
    const target = event.target as Element;
    const attribute = (name: string) => target.closest(`[${name}]`)?.getAttribute(name) ?? null;
    const handle = attribute("data-handle");
    const pan = scroller.current;
    if ((panning || event.button === 1) && pan) {
      return { do: "pan", from: { x: event.clientX, y: event.clientY }, left: pan.scrollLeft, top: pan.scrollTop };
    }
    if (tool === "crop") {
      const was = crop ?? { x: 0, y: 0, ...size };
      return handle ? { do: "crop", from: at, handle: handle as Handle | "move", was } : null;
    }
    if (handle) {
      return grabbed(handle);
    }
    const index = Number(attribute("data-mark") ?? -1);
    const was = marks[index];

    return was ? taken(index, was, at, clicks.current) : beside(at);
  };

  const down = (event: ReactPointerEvent<SVGSVGElement>) => {
    if (event.button > 1) {
      return;
    }
    const { time, x, y } = last.current;
    const again = event.timeStamp - time < 400 && Math.hypot(event.clientX - x, event.clientY - y) < 6;
    clicks.current = again ? 2 : 1;
    last.current = { time: event.timeStamp, x: event.clientX, y: event.clientY };
    event.currentTarget.setPointerCapture(event.pointerId);
    drag.current = pressed(event, spotOn(event.currentTarget, event));
    setBusy(drag.current !== null && drag.current.do !== "draw");
  };

  /* sketched is the mark drawn between two points, straight or square with Shift. */
  const sketched = (kind: Drawing, from: Spot, at: Spot, event: ReactPointerEvent): CaptureMark => {
    const empty = { kind, ...from, width: 1, height: 1 };
    if (kind === "arrow") {
      return aimed({ ...empty, ...look, from }, "to", at, event.shiftKey);
    }
    const corner = held(at, kind, event.altKey);

    return shaped(
      kind === "blur" ? empty : { ...empty, ...look },
      spanned(from, event.shiftKey ? squared(from, corner) : corner),
    );
  };
  /* sketch shows the mark being drawn, once the pointer went far enough to mean it. */
  const sketch = (now: Drag & { do: "draw" }, kind: Drawing, at: Spot, event: ReactPointerEvent) => {
    if (kind === "number" || kind === "text") {
      now.from = at;
      return;
    }
    const near = Math.hypot(at.x - now.from.x, at.y - now.from.y) * scale < 5;
    if (now.index === null && (near || marks.length >= mostMarks)) {
      return;
    }
    now.index ??= marks.length;
    setBusy(true);
    marking.show({ marks: [...marks.slice(0, now.index), sketched(kind, now.from, at, event)], crop });
    options.onPick(now.index);
  };

  /* dragged shows what a drag has made of the picture so far. */
  const dragged = (now: Drag, at: Spot, event: ReactPointerEvent) => {
    switch (now.do) {
      case "move":
        change(now.index, moved(now.was, { x: at.x - now.from.x, y: at.y - now.from.y }, size));
        break;
      case "aim":
        change(now.index, aimed(now.was, now.end, at, event.shiftKey));
        break;
      case "pull": {
        const to = held(at, now.was.kind, event.altKey);
        change(now.index, shaped(now.was, pulled(bounds(now.was), now.handle, to, size)));
        break;
      }
      case "crop": {
        const by = { x: at.x - now.from.x, y: at.y - now.from.y };
        const next =
          now.handle === "move"
            ? moved({ kind: "blur", ...now.was }, by, size)
            : cropped(now.was, now.handle, at, size, ratio);
        marking.show({ marks, crop: { x: next.x, y: next.y, width: next.width, height: next.height } });
        break;
      }
      case "draw":
        if (isDrawing(tool)) {
          sketch(now, tool, at, event);
        }
        break;
      default:
        scroller.current?.scrollTo(now.left - (event.clientX - now.from.x), now.top - (event.clientY - now.from.y));
    }
  };

  const move = (event: ReactPointerEvent<SVGSVGElement>) => {
    const at = spotOn(event.currentTarget, event);
    if (drag.current) {
      dragged(drag.current, at, event);
      return;
    }
    const target = event.target as Element;
    const over = isDrawing(tool) && tool !== "text" && event.pointerType !== "touch" && !panning;
    setHover(over && !target.closest("[data-mark],[data-handle]") ? elementAt(elements, at) : null);
  };

  /* put places the mark a click without a drag asked for. */
  const put = (kind: Drawing, at: Spot) => {
    if (marks.length >= mostMarks) {
      return;
    }
    options.onPick(marks.length);
    if (kind === "text") {
      const label = { kind, x: at.x - 10, y: at.y - 17, width: 1, height: 1, text: "", ...look };
      marking.show({ marks: [...marks, label], crop });
      options.onWrite(marks.length);
      return;
    }
    const mark = placed(kind, elementAt(elements, at), at, { view, elements, look });
    marking.keep({ marks: added(marks, mark), crop });
  };

  const up = () => {
    const done = drag.current;
    drag.current = null;
    setBusy(false);
    setGuides([]);
    setHover(null);
    if (!done || done.do === "pan") {
      return;
    }
    if (done.do !== "draw" || !isDrawing(tool)) {
      marking.keep();
      return;
    }
    if (done.index === null) {
      put(tool, done.from);
    } else {
      const { width, height } = bounds(marks[done.index] ?? { kind: "blur", x: 0, y: 0, width: 0, height: 0 });
      if (Math.max(width, height) < smallestMark / 2) {
        marking.show({ marks: marks.slice(0, done.index), crop });
        options.onPick(null);
      }
      marking.keep();
    }
    /* Numbers come one after another; everything else is placed and then adjusted. */
    if (tool !== "number") {
      options.onTool("select");
    }
  };

  return {
    busy,
    guides,
    hover: hover && isDrawing(tool) ? grown(hover, roomOf(tool)) : null,
    handlers: {
      onPointerDown: down,
      onPointerMove: move,
      onPointerUp: up,
      onPointerCancel: up,
      onPointerLeave: () => setHover(null),
    },
  };
}
