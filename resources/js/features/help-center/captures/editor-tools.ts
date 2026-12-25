/*
 * The tools of the marker editor, with the key that picks each and the
 * one line that says how to use it.
 */
import {
  type RemixiconComponentType,
  RiArrowRightUpLine,
  RiCheckboxBlankLine,
  RiContrastDrop2Line,
  RiCropLine,
  RiCursorLine,
  RiHashtag,
  RiText,
} from "@remixicon/react";

import type { MarkKind } from "@/lib/api/article-captures";

import { kindNames } from "./marks";

export type Drawing = MarkKind;
export type Tool = Drawing | "select" | "crop";

export const isDrawing = (tool: Tool): tool is Drawing => tool !== "select" && tool !== "crop";

export const tools: { id: Tool; label: string; key: string; icon: RemixiconComponentType; hint: string }[] = [
  {
    id: "select",
    label: "Select",
    key: "V",
    icon: RiCursorLine,
    hint: "Click a mark to change it. Pick a tool to add one.",
  },
  {
    id: "arrow",
    label: kindNames.arrow,
    key: "A",
    icon: RiArrowRightUpLine,
    hint: "Click something to point at it, or drag to draw an arrow.",
  },
  {
    id: "box",
    label: kindNames.box,
    key: "R",
    icon: RiCheckboxBlankLine,
    hint: "Click something to frame it, or drag your own frame.",
  },
  {
    id: "number",
    label: kindNames.number,
    key: "N",
    icon: RiHashtag,
    hint: "Click each step in the order people do them.",
  },
  { id: "text", label: kindNames.text, key: "T", icon: RiText, hint: "Click where the label goes, then type." },
  {
    id: "blur",
    label: kindNames.blur,
    key: "B",
    icon: RiContrastDrop2Line,
    hint: "Click something to hide it, or drag over an area. Readers can't undo a blur.",
  },
  {
    id: "crop",
    label: "Crop",
    key: "C",
    icon: RiCropLine,
    hint: "Drag a side or a corner. Marks stay where they are.",
  },
];
