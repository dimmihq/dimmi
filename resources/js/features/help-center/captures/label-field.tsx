/*
 * A text label while it is being typed, in its place on the picture and
 * at the size it will have.
 */
import { useEffect, useRef } from "react";

import type { Area, CaptureMark } from "@/lib/api/article-captures";

import { colors, longestText, sizeOf, tag, textFont } from "./marks";

const placeholder = "Type a label";

export function LabelField({
  mark,
  view,
  scale,
  onType,
  onDone,
}: {
  mark: CaptureMark;
  view: Area;
  scale: number;
  onType: (text: string) => void;
  onDone: () => void;
}) {
  const field = useRef<HTMLInputElement>(null);
  useEffect(() => {
    field.current?.focus();
    field.current?.select();
  }, []);
  const { x, y, width, height } = tag({ ...mark, text: mark.text || placeholder });
  const font = textFont * sizeOf(mark) * scale;

  return (
    <input
      ref={field}
      aria-label="Label text"
      placeholder={placeholder}
      maxLength={longestText}
      autoComplete="off"
      spellCheck
      value={mark.text ?? ""}
      onChange={(event) => onType(event.target.value)}
      onBlur={onDone}
      onKeyDown={(event) => {
        event.stopPropagation();
        if (event.key === "Enter" || event.key === "Escape") {
          event.preventDefault();
          onDone();
        }
      }}
      style={{
        left: (x - view.x) * scale,
        top: (y - view.y) * scale,
        width: width * scale + 4,
        height: height * scale,
        padding: `0 ${font * 0.55}px`,
        fontSize: font,
        borderRadius: font * 0.42,
        background: colors[mark.color ?? "red"],
      }}
      className="absolute font-semibold text-white outline-none ring-2 ring-white placeholder:text-white/70 focus:outline-2 focus:outline-offset-2 focus:outline-blue-400"
    />
  );
}
