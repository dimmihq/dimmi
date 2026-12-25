/*
 * One click puts a mark on what was clicked: a frame or a blur takes its
 * shape, a number stands beside it, and an arrow comes in from the side
 * with the most room. Lines dragged close to an element's edge jump to
 * it, so a frame drawn by hand is straight too.
 */
import type { Area, CaptureMark, Spot } from "@/lib/api/article-captures";

import { badge, frameRoom, grown, type Look, overlap, sizes } from "./marks";

const arrowLength = 96;
const blurRoom = 2;

export type Scene = { view: Area; elements: Area[]; look: Look };

/* tail is where an arrow at an element starts: a way in that covers few other things and stays in the picture. */
function arrowAt(target: Area, { view, elements }: Scene): { from: Spot; to: Spot } {
  const middle = { x: target.x + target.width / 2, y: target.y + target.height / 2 };
  const over = (x: number, y: number) =>
    elements.some((e) => {
      const near = grown(e, frameRoom);
      return x > near.x && y > near.y && x < near.x + near.width && y < near.y + near.height;
    });
  const ways = Array.from({ length: 16 }, (_, i) => {
    const turn = (i * Math.PI) / 8;
    const way = { x: Math.cos(turn), y: Math.sin(turn) };
    const edge = (half: number, along: number) =>
      Math.abs(along) < 0.01 ? Number.POSITIVE_INFINITY : (half + frameRoom + 2) / Math.abs(along);
    const start = Math.min(edge(target.width / 2, way.x), edge(target.height / 2, way.y));
    const at = (along: number) => ({ x: middle.x + way.x * along, y: middle.y + way.y * along });
    const from = at(start + arrowLength);
    const inside =
      from.x > view.x + 12 &&
      from.y > view.y + 12 &&
      from.x < view.x + view.width - 12 &&
      from.y < view.y + view.height - 12;
    const covered = Array.from({ length: 9 }, (_, step) => at(start + 12 * step)).filter((p) => over(p.x, p.y)).length;
    // A slanted arrow from below reads best when the room is the same.
    const cost =
      covered * 2 + (inside ? 0 : 50) + Math.abs(Math.abs(way.x) - 0.7) + (way.y < 0 ? 0.6 : 0) + start / 200;

    return { from, to: at(start), cost };
  });
  const best = ways.reduce((a, b) => (b.cost < a.cost ? b : a));

  return { from: best.from, to: best.to };
}

/* placed is the mark one click makes, on an element or where there is none. */
export function placed(
  kind: "arrow" | "box" | "number" | "blur",
  on: Area | null,
  at: Spot,
  scene: Scene,
): CaptureMark {
  const { view, look } = scene;
  switch (kind) {
    case "blur":
      return {
        kind,
        ...overlap(on ? grown(on, blurRoom) : { x: at.x - 60, y: at.y - 14, width: 120, height: 28 }, view),
      };
    case "box":
      return { kind, ...look, ...overlap(on ?? { x: at.x - 65, y: at.y - 18, width: 130, height: 36 }, view) };
    case "number": {
      const radius = badge * sizes[look.size];
      const spot = on ? { x: Math.max(on.x - radius - 6, view.x + radius + 2), y: on.y + on.height / 2 } : at;
      return { kind, ...look, at: spot, ...grown({ ...spot, width: 0, height: 0 }, radius) };
    }
    default: {
      const target = on ?? { ...at, width: 0, height: 0 };
      return { kind, ...look, ...overlap(target, view), ...arrowAt(target, scene) };
    }
  }
}

/* A line the pointer is held on, to show why it jumped there. */
export type Guide = { x: number } | { y: number };

/* stuck moves a point onto the edges of what is close to it, with the room a mark leaves around them. */
export function stuck(spot: Spot, elements: Area[], room: number, reach: number): { spot: Spot; guides: Guide[] } {
  const nearest = (value: number, edges: number[]) => {
    const best = edges.reduce((a, b) => (Math.abs(b - value) < Math.abs(a - value) ? b : a), Number.POSITIVE_INFINITY);
    return Math.abs(best - value) < reach ? best : null;
  };
  const x = nearest(
    spot.x,
    elements.flatMap((e) => [e.x - room, e.x + e.width + room]),
  );
  const y = nearest(
    spot.y,
    elements.flatMap((e) => [e.y - room, e.y + e.height + room]),
  );

  return {
    spot: { x: x ?? spot.x, y: y ?? spot.y },
    guides: [...(x === null ? [] : [{ x }]), ...(y === null ? [] : [{ y }])],
  };
}

export const roomOf = (kind: string) => (kind === "box" ? frameRoom : blurRoom);
