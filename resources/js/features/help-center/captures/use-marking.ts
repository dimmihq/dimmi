/*
 * What a teammate made of a screenshot so far: its marks and its crop,
 * with every step to go back to. A drag shows many states and is one
 * step, so a change is shown first and kept when it is done.
 */
import { useCallback, useMemo, useReducer } from "react";

import type { Area, ArticleCapture, CaptureMark } from "@/lib/api/article-captures";

import { settled } from "./marks";

export type Marking = { marks: CaptureMark[]; crop: Area | null };

type State = { now: Marking; kept: Marking; past: Marking[]; future: Marking[] };
type Action = { do: "show"; next: Marking } | { do: "keep" } | { do: "undo" } | { do: "redo" };

const same = (a: Marking, b: Marking) => a === b || JSON.stringify(a) === JSON.stringify(b);

export function stepped(state: State, action: Action): State {
  const { now, kept, past, future } = state;
  switch (action.do) {
    case "show":
      return { ...state, now: action.next };
    case "keep":
      return same(now, kept) ? { ...state, now: kept } : { now, kept: now, past: [...past, kept], future: [] };
    case "undo": {
      const back = past.at(-1);
      return back ? { now: back, kept: back, past: past.slice(0, -1), future: [kept, ...future] } : state;
    }
    default: {
      const [ahead, ...rest] = future;
      return ahead ? { now: ahead, kept: ahead, past: [...past, kept], future: rest } : state;
    }
  }
}

export function opened(capture: Pick<ArticleCapture, "marks" | "crop">): State {
  const now = { marks: settled(capture.marks), crop: capture.crop };

  return { now, kept: now, past: [], future: [] };
}

export function useMarking(capture: ArticleCapture) {
  const [state, dispatch] = useReducer(stepped, capture, opened);
  const show = useCallback((next: Marking) => dispatch({ do: "show", next }), []);
  const keep = useCallback((next?: Marking) => {
    if (next) {
      dispatch({ do: "show", next });
    }
    dispatch({ do: "keep" });
  }, []);
  const undo = useCallback(() => dispatch({ do: "undo" }), []);
  const redo = useCallback(() => dispatch({ do: "redo" }), []);
  const first = state.past[0] ?? state.kept;

  return useMemo(
    () => ({
      ...state.now,
      show,
      keep,
      undo,
      redo,
      canUndo: state.past.length > 0,
      canRedo: state.future.length > 0,
      changed: !same(first, state.now),
    }),
    [state, first, show, keep, undo, redo],
  );
}
