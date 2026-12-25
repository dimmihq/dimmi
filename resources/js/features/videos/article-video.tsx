/*
 * A narrated video in an article that is being written: the player readers
 * get, and recording it again after the product changed. That takes a few
 * minutes, so the teammate can go on writing meanwhile. The new video
 * is offered in the old one's place wherever the article plays it, by its
 * address, and undo brings the old one back.
 */
import { RiVideoAddLine } from "@remixicon/react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import type { Editor } from "@tiptap/react";
import { useEffect } from "react";

import { toast } from "@/components/base/toast/toast";
import { useAccount } from "@/features/settings/use-account";
import { type ArticleVideoStatus, articleVideoQuery, remakeArticleVideo, showArticleVideo } from "@/lib/api/videos";

import { swapVideo } from "./swap-video";

const POLL_MS = 4000;

const steps: Record<ArticleVideoStatus, string | null> = {
  rehearsing: "Preparing…",
  waiting: "Waiting to record…",
  recording: "Recording…",
  writing: "Writing the narration…",
  speaking: "Adding the voice…",
  rendering: "Finishing the video…",
  ready: null,
  failed: null,
};

export function ArticlePlayer({ src, title }: { src: string; title: string }) {
  const beside = src.replace(/\.mp4$/, "");

  return (
    <video
      key={src}
      src={src}
      poster={`${beside}.jpg`}
      controls
      playsInline
      preload="none"
      aria-label={title || "Video"}
    >
      <track kind="captions" src={`${beside}.vtt`} label="CC" />
    </video>
  );
}

/*
 * useRemake records a video again and waits for it. Whoever started it
 * hears how it went; the wait goes on in the query cache, so picking
 * another block does not lose it.
 */
function useRemake(workspace: string, path: string) {
  const client = useQueryClient();
  const query = articleVideoQuery(workspace, path);
  const { data: video } = useQuery({ ...query, enabled: workspace !== "" });
  const busy = video ? steps[video.status] !== null : false;
  const id = video?.id ?? "";
  const { data: latest } = useQuery({
    queryKey: ["workspace", workspace, "article-video", id],
    queryFn: () => showArticleVideo(workspace, id),
    enabled: busy,
    refetchInterval: POLL_MS,
  });

  useEffect(() => {
    if (latest && video && latest.updated_at > video.updated_at) {
      client.setQueryData(query.queryKey, latest);
    }
  }, [latest, video, client, query.queryKey]);

  const start = useMutation({
    mutationFn: () => remakeArticleVideo(workspace, id),
    onSuccess: (started) => {
      client.setQueryData(query.queryKey, started);
      toast.success("Recording the video again", { description: "This takes a few minutes. You can keep writing." });
    },
    onError: (error) => toast.error("Video not recorded again", { description: error.message }),
  });

  return { video, busy, start };
}

const button =
  "flex h-8 shrink-0 cursor-pointer items-center gap-1.5 rounded-lg px-2 text-body-2-medium whitespace-nowrap text-text-secondary outline-none hover:bg-background-secondary-hover focus-visible:ring-2 focus-visible:ring-border-focus-ring disabled:cursor-default disabled:opacity-60";

/*
 * RecordAgain is what the bar over a video adds when Operator made it.
 */
export function RecordAgain({ editor, path }: { editor: Editor; path: string }) {
  const workspace = useAccount().workspace.id;
  const { video, busy, start } = useRemake(workspace, path);
  if (!video) {
    return null;
  }
  if (video.path && video.path !== path && !busy) {
    return (
      <button
        type="button"
        onMouseDown={(event) => event.preventDefault()}
        onClick={() => {
          if (swapVideo(editor, video)) {
            toast.success("New video in place", { description: "Undo brings the old one back." });
          }
        }}
        className={button}
      >
        <RiVideoAddLine aria-hidden className="size-4" />
        Use the new recording
      </button>
    );
  }
  if (!video.can_remake) {
    return null;
  }

  return (
    <button
      type="button"
      disabled={busy || start.isPending}
      title={video.status === "failed" ? (video.failure ?? undefined) : undefined}
      onMouseDown={(event) => event.preventDefault()}
      onClick={() => start.mutate()}
      className={button}
    >
      <RiVideoAddLine aria-hidden className="size-4" />
      {steps[video.status] ?? (video.status === "failed" ? "Try recording again" : "Record again")}
    </button>
  );
}
