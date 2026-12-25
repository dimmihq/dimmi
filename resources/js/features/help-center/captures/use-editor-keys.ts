/*
 * The keyboard in the marker editor: a letter picks a tool, the arrow
 * keys move the picked mark, and ⌘ or Ctrl does what it does elsewhere.
 */
import type { KeyboardEvent } from "react";

import type { Spot } from "@/lib/api/article-captures";

import { type Tool, tools } from "./editor-tools";

type Options = {
  /* True while nothing may change, as when the picture is being saved. */
  off: boolean;
  /* True while the editor asks whether to throw away changes. */
  asking: boolean;
  onStay: () => void;
  onBack: () => void;
  onTool: (tool: Tool) => void;
  onRemove: () => void;
  onCopy: () => void;
  onUndo: () => void;
  onRedo: () => void;
  onDone: () => void;
  onZoom: (step: number) => void;
  onPan: (panning: boolean) => void;
  onNudge: (by: Spot) => void;
  onEnter: () => void;
};

type Runs = Map<string, () => void>;

export function useEditorKeys(options: Options) {
  const withCommand = (shift: boolean): Runs =>
    new Map([
      ["z", shift ? options.onRedo : options.onUndo],
      ["y", options.onRedo],
      ["d", options.onCopy],
      ["enter", options.onDone],
    ]);
  const alone = (by: number, onButton: boolean): Runs => {
    const runs: Runs = new Map([
      ["escape", options.onBack],
      ["backspace", options.onRemove],
      ["delete", options.onRemove],
      ["+", () => options.onZoom(1)],
      ["=", () => options.onZoom(1)],
      ["-", () => options.onZoom(-1)],
      ["0", () => options.onZoom(0)],
      ["arrowleft", () => options.onNudge({ x: -by, y: 0 })],
      ["arrowright", () => options.onNudge({ x: by, y: 0 })],
      ["arrowup", () => options.onNudge({ x: 0, y: -by })],
      ["arrowdown", () => options.onNudge({ x: 0, y: by })],
    ]);
    for (const tool of tools) {
      runs.set(tool.key.toLowerCase(), () => options.onTool(tool.id));
    }
    // On a button these two press it.
    if (!onButton) {
      runs.set(" ", () => options.onPan(true));
      runs.set("enter", options.onEnter);
    }

    return runs;
  };
  /* runOf is what a key stands for just now. */
  const runOf = (event: KeyboardEvent): (() => void) | undefined => {
    const key = event.key.toLowerCase();
    if (options.asking) {
      return key === "escape" ? options.onStay : undefined;
    }
    if (options.off) {
      return undefined;
    }
    const onButton = (event.target as Element).closest("button") !== null;
    const runs =
      event.metaKey || event.ctrlKey ? withCommand(event.shiftKey) : alone(event.shiftKey ? 10 : 1, onButton);

    return runs.get(key);
  };

  return {
    onKeyDown: (event: KeyboardEvent) => {
      const run = runOf(event);
      if (run) {
        event.preventDefault();
        event.stopPropagation();
        run();
      }
    },
    onKeyUp: (event: KeyboardEvent) => {
      if (event.key === " ") {
        options.onPan(false);
      }
    },
  };
}
