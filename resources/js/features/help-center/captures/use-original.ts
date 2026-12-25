/*
 * The screenshot without its marks, for the editor to draw them on.
 */
import { useQuery } from "@tanstack/react-query";
import { useEffect, useState } from "react";

import { type ArticleCapture, captureOriginal } from "@/lib/api/article-captures";

/*
 * blurredOf is a picture blurred the way the server hides an area: made
 * so small that nothing can be read, then large again.
 */
function blurredOf(image: HTMLImageElement, width: number, height: number): string | null {
  const [small, large] = [document.createElement("canvas"), document.createElement("canvas")];
  small.width = Math.max(Math.round(width / 9), 1);
  small.height = Math.max(Math.round(height / 9), 1);
  large.width = Math.max(Math.round(width / 2), 1);
  large.height = Math.max(Math.round(height / 2), 1);
  const [down, up] = [small.getContext("2d"), large.getContext("2d")];
  if (!down || !up) {
    return null;
  }
  down.imageSmoothingQuality = "high";
  down.drawImage(image, 0, 0, small.width, small.height);
  up.imageSmoothingQuality = "high";
  up.drawImage(small, 0, 0, large.width, large.height);

  return large.toDataURL("image/png");
}

/*
 * useOriginal loads the clean picture and gives it an address only this
 * page can open, let go when the editor closes.
 */
export function useOriginal(workspace: string, capture: ArticleCapture) {
  const original = useQuery({
    queryKey: ["workspace", workspace, "article-captures", capture.id, "original", capture.taken_at],
    queryFn: () => captureOriginal(workspace, capture.id),
    staleTime: Number.POSITIVE_INFINITY,
  });
  const [picture, setPicture] = useState<{ address: string; blurred: string | null } | null>(null);
  const blob = original.data;
  const { width, height } = capture;
  useEffect(() => {
    if (!blob) {
      return;
    }
    const address = URL.createObjectURL(blob);
    const image = new Image();
    image.onload = () => setPicture({ address, blurred: blurredOf(image, width, height) });
    image.src = address;

    return () => {
      image.onload = null;
      URL.revokeObjectURL(address);
    };
  }, [blob, width, height]);

  return { picture, failed: original.isError };
}
