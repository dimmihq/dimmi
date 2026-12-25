import type { Editor } from "@tiptap/react";

import { type ArticleVideo, videoPath } from "@/lib/api/videos";

/*
 * swapVideo plays the newest version everywhere the article plays an
 * earlier one, and reports whether it did.
 */
export function swapVideo(editor: Editor, video: ArticleVideo): boolean {
  const { tr, doc } = editor.state;
  doc.descendants((node, position) => {
    const path = node.type.name === "embed" ? videoPath(String(node.attrs.src ?? "")) : null;
    if (path && video.path && path !== video.path && video.paths.includes(path)) {
      tr.setNodeMarkup(position, undefined, { ...node.attrs, src: video.path });
    }
  });
  if (!tr.docChanged) {
    return false;
  }
  editor.view.dispatch(tr);

  return true;
}
