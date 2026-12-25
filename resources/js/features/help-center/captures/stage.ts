/*
 * How the picture lies in the window: sized to the room there is, zoomed
 * around the middle of the screen or the pointer, and gliding when
 * readers are to see another part of it. It grows out of its place in the
 * article when the editor opens and goes back there when it closes.
 */
import { type RefObject, useEffect, useLayoutEffect, useRef, useState } from "react";

import type { Area } from "@/lib/api/article-captures";

import { between } from "./marks";

const calm = () => window.matchMedia?.("(prefers-reduced-motion: reduce)").matches ?? true;

const sameArea = (a: Area, b: Area) => a.x === b.x && a.y === b.y && a.width === b.width && a.height === b.height;

/* useGlide follows an area over a quarter of a second, or at once while it is being dragged. */
export function useGlide(to: Area): Area {
  const [now, setNow] = useState(to);
  const shown = useRef(now);
  const { x, y, width, height } = to;
  useEffect(() => {
    const target = { x, y, width, height };
    const from = shown.current;
    if (sameArea(from, target)) {
      return;
    }
    const start = performance.now();
    let frame = 0;
    const step = (time: number) => {
      const part = calm() ? 1 : between((time - start) / 260, 0, 1);
      const eased = 1 - (1 - part) ** 4;
      const mix = (a: number, b: number) => a + (b - a) * eased;
      shown.current =
        part === 1
          ? target
          : {
              x: mix(from.x, x),
              y: mix(from.y, y),
              width: mix(from.width, width),
              height: mix(from.height, height),
            };
      setNow(shown.current);
      if (part < 1) {
        frame = requestAnimationFrame(step);
      }
    };
    frame = requestAnimationFrame(step);

    return () => cancelAnimationFrame(frame);
  }, [x, y, width, height]);

  return now;
}

/* useStage is the scale the picture is shown at, and the zoom on top of it. */
export function useStage(
  scroller: RefObject<HTMLDivElement | null>,
  stage: RefObject<HTMLDivElement | null>,
  view: Area,
) {
  const [room, setRoom] = useState({ width: window.innerWidth, height: window.innerHeight });
  const [zoom, setZoom] = useState(1);
  /* The spot of the picture that must stay where it is on the screen. */
  const anchor = useRef<{ x: number; y: number; along: number; down: number } | null>(null);
  useLayoutEffect(() => {
    const node = scroller.current;
    if (!node) {
      return;
    }
    const measure = () => setRoom({ width: node.clientWidth, height: node.clientHeight });
    measure();
    window.addEventListener("resize", measure);

    return () => window.removeEventListener("resize", measure);
  }, [scroller]);
  const beside = room.width < 640 ? 24 : 96;
  const fit = Math.max(Math.min((room.width - beside) / view.width, (room.height - 24) / view.height, 1.6), 0.05);
  const scale = fit * zoom;
  useLayoutEffect(() => {
    const kept = anchor.current;
    anchor.current = null;
    if (kept && stage.current && zoom > 0) {
      const now = stage.current.getBoundingClientRect();
      scroller.current?.scrollBy(now.left + kept.along * now.width - kept.x, now.top + kept.down * now.height - kept.y);
    }
  }, [zoom, scroller, stage]);
  const zoomTo = (next: number, x = window.innerWidth / 2, y = window.innerHeight / 2) => {
    const now = stage.current?.getBoundingClientRect();
    if (now) {
      anchor.current = { x, y, along: (x - now.left) / now.width, down: (y - now.top) / now.height };
    }
    setZoom(between(next, 1, 5));
  };

  return { scale, zoom, zoomTo };
}

export const zoomStep = 1.35;

/*
 * useWheelZoom zooms the picture with a pinch or with the wheel and ⌘ or
 * Ctrl, in place of the page.
 */
export function useWheelZoom(
  scroller: RefObject<HTMLDivElement | null>,
  zoom: number,
  zoomTo: (zoom: number, x: number, y: number) => void,
) {
  const now = useRef({ zoom, zoomTo });
  now.current = { zoom, zoomTo };
  useEffect(() => {
    const node = scroller.current;
    const wheel = (event: WheelEvent) => {
      if (event.ctrlKey || event.metaKey) {
        event.preventDefault();
        now.current.zoomTo(now.current.zoom * Math.exp(-event.deltaY * 0.01), event.clientX, event.clientY);
      }
    };
    node?.addEventListener("wheel", wheel, { passive: false });

    return () => node?.removeEventListener("wheel", wheel);
  }, [scroller]);
}

/* fly moves the picture between its place in the article and the editor. */
export async function fly(stage: HTMLElement, place: DOMRect | null, back: boolean) {
  if (!place || place.width === 0 || calm() || !stage.animate) {
    return;
  }
  const at = stage.getBoundingClientRect();
  const there = {
    transform: `translate(${place.left - at.left}px, ${place.top - at.top}px) scale(${place.width / at.width}, ${place.height / at.height})`,
  };
  const frames = back ? [{ transform: "none" }, there] : [there, { transform: "none" }];
  const flight = stage.animate(frames, {
    duration: back ? 300 : 420,
    easing: "cubic-bezier(0.32, 0.72, 0, 1)",
    fill: back ? "forwards" : "none",
  });
  await flight.finished.catch(() => undefined);
}
