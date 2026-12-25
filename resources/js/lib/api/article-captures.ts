/*
 * The screenshots Operator took for an article. A screenshot is kept
 * apart from the marks drawn on it, so a teammate can move one or have
 * the picture taken again. Every change makes a new picture at a new
 * address, and the earlier addresses keep working.
 */
import { queryOptions } from "@tanstack/react-query";

import { request, requestFile } from "./client";

export const MARK_KINDS = ["arrow", "box", "number", "blur"] as const;

export type MarkKind = (typeof MARK_KINDS)[number];

export interface Area {
  x: number;
  y: number;
  width: number;
  height: number;
}

/* One mark: the area it is about, in the clean picture's own size. */
export interface CaptureMark extends Area {
  kind: MarkKind;
  /* What a number shows. */
  number?: number;
}

export interface ArticleCapture {
  id: string;
  object: "article_capture";
  status: "pending" | "ready" | "failed";
  description: string;
  page_title: string;
  /* Where readers load the newest picture from. */
  path: string;
  paths: string[];
  width: number;
  height: number;
  marks: CaptureMark[];
  crop: Area | null;
  /* False once its product is no longer connected. */
  can_retake: boolean;
  taken_at: string | null;
  created_at: string;
  updated_at: string;
}

/*
 * capturePath is the address of a picture dimmi keeps, without its host
 * or layout, or null for any other picture.
 */
export function capturePath(src: string): string | null {
  return /\/help-images\/[\w-]+\.png/.exec(src)?.[0] ?? null;
}

/* The screenshot behind a picture, or null when it is not one. */
export function captureQuery(workspace: string, path: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "article-captures", path],
    queryFn: async () => {
      const query = new URLSearchParams({ paths: path }).toString();
      const found = await request<ArticleCapture[]>("GET", `/article-captures?${query}`, undefined, { workspace });

      return found[0] ?? null;
    },
    staleTime: 60_000,
  });
}

export function markCapture(workspace: string, capture: string, body: { marks: CaptureMark[]; crop?: Area }) {
  return request<ArticleCapture>("PATCH", `/article-captures/${capture}`, body, { workspace });
}

/* Visits the product again, which can take a minute or two. */
export function retakeCapture(workspace: string, capture: string) {
  return request<ArticleCapture>("POST", `/article-captures/${capture}/retakes`, undefined, { workspace });
}

/* The picture without its marks, which only people who edit articles may see. */
export async function captureOriginal(workspace: string, capture: string): Promise<Blob> {
  return (await requestFile(`/article-captures/${capture}/original`, "image/png", { workspace })).blob;
}
