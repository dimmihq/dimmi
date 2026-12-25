/*
 * Changing a screenshot from the article it is in: marking it, or having
 * it taken again. The new picture takes the old one's place wherever the
 * article shows it, found by its address, since a teammate may have
 * moved it or gone on writing meanwhile. Undo brings the old one back.
 */
import { useMutation, useQueryClient } from "@tanstack/react-query";
import type { Editor } from "@tiptap/react";
import { useState } from "react";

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

export function useCaptureTools(workspace: string) {
  const client = useQueryClient();
  const [marking, setMarking] = useState<{ editor: Editor; capture: ArticleCapture } | null>(null);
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
    mark: (editor: Editor, capture: ArticleCapture) => setMarking({ editor, capture }),
    retake: (editor: Editor, capture: ArticleCapture) => retake.mutate({ editor, capture }),
    close: () => setMarking(null),
    saved: (capture: ArticleCapture) => {
      if (marking) {
        place(marking.editor, capture);
      }
      setMarking(null);
    },
  };
}

export type CaptureTools = ReturnType<typeof useCaptureTools>;
