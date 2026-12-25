/*
 * Changing a screenshot from the article it is in: marking it, or having
 * it taken again. The new picture takes the old one's place wherever the
 * article shows it, found by its address, since a teammate may have
 * moved it or gone on writing meanwhile. Undo brings the old one back.
 */
import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { Editor } from "@tiptap/react";
import { useCallback, useRef, useState } from "react";

import { toast } from "@/components/base/toast/toast";
import { type ArticleCapture, capturePath, captureQuery, retakeCapture } from "@/lib/api/article-captures";

/*
 * swapPicture shows the new picture everywhere the article shows any of
 * the screenshot's earlier ones, and reports whether it did.
 */
export function swapPicture(editor: Editor, capture: ArticleCapture): boolean {
  const { tr, doc } = editor.state;
  doc.descendants((node, position) => {
    const path = node.type.name === "image" ? capturePath(String(node.attrs.src ?? "")) : null;
    if (path && path !== capture.path && capture.paths.includes(path)) {
      const src = String(node.attrs.src).replace(path, capture.path);
      tr.setNodeMarkup(position, undefined, { ...node.attrs, src });
    }
  });
  if (!tr.docChanged) {
    return false;
  }
  editor.view.dispatch(tr);

  return true;
}

/*
 * imageOf is the picture of a screenshot in the article.
 */
function imageOf(editor: Editor, capture: ArticleCapture): HTMLImageElement | null {
  const images = editor.isDestroyed ? [] : [...editor.view.dom.querySelectorAll("img")];

  return images.find((image) => capture.paths.includes(capturePath(image.src) ?? "")) ?? null;
}

/*
 * loaded waits until a picture can show at once, for a moment at most: a
 * slow network must not hold up the editor.
 */
async function loaded(src: string) {
  const image = new Image();
  image.src = src;
  await Promise.race([image.decode().catch(() => undefined), new Promise((resolve) => setTimeout(resolve, 2000))]);
}

export function useCaptureTools(workspace: string) {
  const client = useQueryClient();
  const [marking, setMarking] = useState<{ editor: Editor; capture: ArticleCapture; now: ArticleCapture } | null>(null);
  const shown = useRef(marking);
  shown.current = marking;
  const where = useCallback(() => {
    const open = shown.current;

    return (open && imageOf(open.editor, open.now)?.getBoundingClientRect()) ?? null;
  }, []);
  const close = useCallback(() => setMarking(null), []);
  const place = (editor: Editor, capture: ArticleCapture) => {
    client.setQueryData(captureQuery(workspace, capture.path).queryKey, capture);

    return !editor.isDestroyed && swapPicture(editor, capture);
  };
  const retake = useMutation({
    mutationFn: ({ capture }: { editor: Editor; capture: ArticleCapture }) => retakeCapture(workspace, capture.id),
    onSuccess: (capture, { editor }) => {
      if (place(editor, capture)) {
        toast.success("New screenshot in place", { description: "Undo brings the old one back." });
      }
    },
    onError: (error) => toast.error("Screenshot not retaken", { description: error.message }),
  });

  return {
    marking: marking?.capture ?? null,
    retaking: retake.isPending ? retake.variables.capture.id : null,
    mark: (editor: Editor, capture: ArticleCapture) => setMarking({ editor, capture, now: capture }),
    retake: (editor: Editor, capture: ArticleCapture) => retake.mutate({ editor, capture }),
    close,
    where,
    saved: async (capture: ArticleCapture) => {
      await loaded(capture.path);
      if (marking) {
        setMarking({ ...marking, now: capture });
        place(marking.editor, capture);
      }
    },
  };
}

export type CaptureTools = ReturnType<typeof useCaptureTools>;
