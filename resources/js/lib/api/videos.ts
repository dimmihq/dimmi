/*
 * The narrated videos Operator makes of a workspace's product: how they
 * sound and look, everything there is to choose from, and the videos in
 * an article, which can be recorded again.
 */
import { queryOptions } from "@tanstack/react-query";

import { request, requestBody, requestFile } from "./client";

export type VideoBackdrop = "soft" | "sunset" | "night" | "paper" | "brand" | "none";
export type VideoCaptions = "below" | "box" | "off";
export type VideoCaptionSize = "small" | "medium" | "large";

export interface VideoPronunciation {
  word: string;
  say: string;
}

export interface VideoSettings {
  object: "video_settings";
  voice: string;
  /* The code of the language that is spoken, such as en. */
  language: string;
  backdrop: VideoBackdrop;
  captions: VideoCaptions;
  /* The color things are pointed out in, such as #2563eb. */
  accent: string;
  /* Empty for none, a track's key, or own for the uploaded file. */
  music: string;
  music_name: string;
  pronunciations: VideoPronunciation[];
  caption_font: string;
  caption_size: VideoCaptionSize;
  /* The color of words on the video, and of the box behind them or none. */
  caption_color: string;
  caption_box: string;
}

export type VideoSettingsChange = Partial<Omit<VideoSettings, "object" | "music_name">>;

export interface VideoChoice {
  key: string;
  name: string;
  about?: string;
  sample?: string;
}

export interface VideoSettingsView {
  data: VideoSettings;
  options: {
    voices: VideoChoice[];
    languages: VideoChoice[];
    backdrops: VideoBackdrop[];
    captions: VideoCaptions[];
    tracks: VideoChoice[];
    caption_fonts: VideoChoice[];
    caption_sizes: VideoCaptionSize[];
  };
  /* Whether this install has a recorder and a voice to make videos with. */
  videos_available: boolean;
}

export const OWN_MUSIC = "own";
export const MAX_MUSIC_BYTES = 15 * 1024 * 1024;

export function videoSettingsKey(workspace: string) {
  return ["workspace", workspace, "video-settings"];
}

export function videoSettingsQuery(workspace: string) {
  return queryOptions({
    queryKey: videoSettingsKey(workspace),
    queryFn: () => requestBody<VideoSettingsView>("GET", "/video-settings", undefined, { workspace }),
  });
}

export function updateVideoSettings(workspace: string, change: VideoSettingsChange) {
  return requestBody<VideoSettingsView>("PATCH", "/video-settings", change, { workspace });
}

/* Keeps a sound file and plays it under the videos from now on. */
export function uploadVideoMusic(workspace: string, file: File) {
  const form = new FormData();
  form.append("music", file);

  return requestBody<VideoSettingsView>("POST", "/video-settings/music", form, { workspace });
}

/* A voice saying a sentence in a language. */
export async function voiceSample(workspace: string, voice: string, language: string): Promise<Blob> {
  const query = new URLSearchParams({ language }).toString();

  return (await requestFile(`/video-settings/voices/${voice}?${query}`, "audio/mpeg", { workspace })).blob;
}

/* A track, or the workspace's own music. */
export async function videoMusic(workspace: string, track: string): Promise<Blob> {
  return (await requestFile(`/video-settings/music/${track}`, "audio/*", { workspace })).blob;
}

export type VideoKind = "guide" | "launch" | "walkthrough" | "explainer" | "comparison" | "overview" | "teaser";

/*
 * What Operator keeps to for a kind of video. The fields after wishes are
 * empty where the settings hold.
 */
export interface VideoPreference {
  object: "video_preference";
  kind: VideoKind | "every";
  wishes: string;
  voice: string;
  language: string;
  backdrop: VideoBackdrop | "";
  captions: VideoCaptions | "";
  accent: string;
  music: string;
  caption_font: string;
  caption_size: VideoCaptionSize | "";
  caption_color: string;
  caption_box: string;
}

export function videoPreferencesQuery(workspace: string) {
  return queryOptions({
    queryKey: ["video-preferences", workspace],
    queryFn: async () =>
      (await requestBody<{ data: VideoPreference[] }>("GET", "/video-preferences", undefined, { workspace })).data,
  });
}

export function rewordVideoPreference(workspace: string, kind: string, wishes: string) {
  return requestBody<unknown>("PATCH", `/video-preferences/${kind}`, { wishes }, { workspace });
}

export function forgetVideoPreference(workspace: string, kind: string) {
  return request<void>("DELETE", `/video-preferences/${kind}`, undefined, { workspace });
}

export type ArticleVideoStatus =
  | "rehearsing"
  | "waiting"
  | "recording"
  | "writing"
  | "speaking"
  | "rendering"
  | "ready"
  | "failed";

export interface ArticleVideo {
  id: string;
  object: "article_video";
  status: ArticleVideoStatus;
  kind: VideoKind;
  title: string;
  /* Where readers load the newest version from, empty before there is one. */
  path: string;
  paths: string[];
  seconds: number;
  /* Why the last recording did not work. */
  failure: string | null;
  can_remake: boolean;
  created_at: string;
  updated_at: string;
}

/*
 * videoPath is the address of a video dimmi keeps, without its host, or
 * null for any other address.
 */
export function videoPath(src: string): string | null {
  return /\/help-videos\/[\w-]+\.mp4/.exec(src)?.[0] ?? null;
}

/* The video behind an address, or null when it is not one Operator made. */
export function articleVideoQuery(workspace: string, path: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "article-videos", path],
    queryFn: async () => {
      const query = new URLSearchParams({ paths: path }).toString();
      const found = await request<ArticleVideo[]>("GET", `/article-videos?${query}`, undefined, { workspace });

      return found[0] ?? null;
    },
    staleTime: 60_000,
  });
}

export function showArticleVideo(workspace: string, video: string) {
  return request<ArticleVideo>("GET", `/article-videos/${video}`, undefined, { workspace });
}

/* Records the same steps again, which takes a few minutes. */
export function remakeArticleVideo(workspace: string, video: string) {
  return request<ArticleVideo>("POST", `/article-videos/${video}/recordings`, undefined, { workspace });
}
