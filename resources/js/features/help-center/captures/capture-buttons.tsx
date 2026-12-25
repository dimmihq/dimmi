/*
 * What the bar over a picture adds when the picture is a screenshot
 * Operator took: marking it, and taking it again while its product is
 * connected. For any other picture it adds nothing.
 */
import { RiCameraLine, RiMarkPenLine } from "@remixicon/react";
import { useQuery } from "@tanstack/react-query";
import type { Editor } from "@tiptap/react";

import { capturePath, captureQuery } from "@/lib/api/article-captures";

import type { CaptureTools } from "./use-capture-tools";

const button =
  "flex h-7 shrink-0 cursor-pointer items-center gap-1.5 rounded-lg px-2 text-body-2-medium whitespace-nowrap text-text-secondary outline-none hover:bg-background-secondary-hover focus-visible:ring-2 focus-visible:ring-border-focus-ring disabled:opacity-60";

export function CaptureButtons({
  workspace,
  editor,
  src,
  tools,
}: {
  workspace: string;
  editor: Editor;
  src: string;
  tools: CaptureTools;
}) {
  const path = capturePath(src);
  const found = useQuery({ ...captureQuery(workspace, path ?? ""), enabled: path !== null });
  const capture = path === null ? null : (found.data ?? null);
  if (!capture) {
    return null;
  }
  const retaking = tools.retaking === capture.id;

  return (
    <>
      <span aria-hidden className="mx-0.5 h-5 w-px bg-separator-border" />
      <button
        type="button"
        onMouseDown={(event) => event.preventDefault()}
        onClick={() => tools.mark(editor, capture)}
        className={button}
      >
        <RiMarkPenLine aria-hidden className="size-4" />
        Mark
      </button>
      {capture.can_retake ? (
        <button
          type="button"
          disabled={retaking}
          onMouseDown={(event) => event.preventDefault()}
          onClick={() => tools.retake(editor, capture)}
          className={button}
        >
          <RiCameraLine aria-hidden className="size-4" />
          {retaking ? "Retaking…" : "Retake"}
        </button>
      ) : null}
    </>
  );
}
