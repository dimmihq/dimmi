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
  /* The color of highlights, clicks and the presenter's set, such as #2563eb. */
  accent: string;
  /* Empty for none, a track's key, or own for the uploaded file. */
  music: string;
  music_name: string;
  pronunciations: VideoPronunciation[];
  /* Who is on camera: a ready-made presenter's key, an own one's id, or empty for nobody. */
  presenter: string;
  presenter_place: string;
  /* How they appear, by the key of one of the options. */
  presenter_style: string;
  caption_font: string;
  caption_size: VideoCaptionSize;
  /* The color of words on the video, and of the box behind them or none. */
  caption_color: string;
  caption_box: string;
}

export type VideoSettingsChange = Partial<Omit<VideoSettings, "object" | "music_name">>;

/* Turning presenters on is saved at once, apart from what the page changes. */
export interface PresentersChange {
  presenters_enabled: boolean;
}

export interface VideoChoice {
  key: string;
  name: string;
  about?: string;
  sample?: string;
}

/* A presenter that comes with dimmi, and the voice that suits them. */
export interface ReadyMadePresenter {
  key: string;
  name: string;
  voice: string;
}

export interface VideoSettingsView {
  data: VideoSettings;
  options: {
    voices: VideoChoice[];
    languages: VideoChoice[];
    backdrops: VideoBackdrop[];
    captions: VideoCaptions[];
    tracks: VideoChoice[];
    presenters: ReadyMadePresenter[];
    presenter_places: VideoChoice[];
    presenter_styles: VideoChoice[];
    caption_fonts: VideoChoice[];
    caption_sizes: VideoCaptionSize[];
  };
  /* Whether this install has a recorder and a voice to make videos with. */
  videos_available: boolean;
  /* Whether presenters are on, with the keys to draw them and put them on camera. */
  presenters_available: boolean;
  /* Whether the workspace has them turned on, with a working key or without. */
  presenters_enabled: boolean;
  /* Whether there is a key for their clips that passed its check. */
  presenters_key_ready: boolean;
  /* What dimmi charges for each video with a presenter, 0 for nothing. */
  presenter_video_fee_usd: number;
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

export function updateVideoSettings(workspace: string, change: VideoSettingsChange | PresentersChange) {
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

/* One of the workspace's own presenters, drawn from a description. */
export interface VideoPresenter {
  id: string;
  object: "video_presenter";
  status: "drawing" | "choosing" | "ready" | "failed";
  /* Why no picture could be drawn. */
  failure: string | null;
  name: string;
  description: string;
  /* How many pictures there are to choose from, and the chosen one. */
  pictures: number;
  picture: number | null;
  created_at: string;
}

const DRAWING_POLL = 2500;

export function videoPresentersKey(workspace: string) {
  return ["workspace", workspace, "video-presenters"];
}

/* The workspace's own presenters, asked for again while one is drawn. */
export function videoPresentersQuery(workspace: string) {
  return queryOptions({
    queryKey: videoPresentersKey(workspace),
    queryFn: () => request<VideoPresenter[]>("GET", "/video-presenters", undefined, { workspace }),
    refetchInterval: ({ state }) => (state.data?.some((each) => each.status === "drawing") ? DRAWING_POLL : false),
  });
}

export function drawVideoPresenter(workspace: string, description: string) {
  return request<VideoPresenter>("POST", "/video-presenters", { description }, { workspace });
}

export function chooseVideoPresenter(workspace: string, presenter: string, choice: { picture: number; name: string }) {
  return request<VideoPresenter>("PATCH", `/video-presenters/${presenter}`, choice, { workspace });
}

export function deleteVideoPresenter(workspace: string, presenter: string) {
  return request<void>("DELETE", `/video-presenters/${presenter}`, undefined, { workspace });
}

/* asAddress writes a file out as an address a page can show. */
function asAddress(file: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result));
    reader.onerror = () => reject(reader.error);
    reader.readAsDataURL(file);
  });
}

/* A picture of a presenter; a ready-made one has a single picture. */
export function presenterPictureQuery(workspace: string, presenter: string, picture: number) {
  return queryOptions({
    queryKey: ["workspace", workspace, "video-presenter-pictures", presenter, picture],
    queryFn: async () => {
      const path = `/video-presenters/${presenter}/pictures/${picture}`;

      return asAddress((await requestFile(path, "image/jpeg", { workspace })).blob);
    },
    staleTime: Number.POSITIVE_INFINITY,
  });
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
  /* Who presents this kind, by key or by name, or none. */
  presenter: string;
  presenter_place: string;
  presenter_style: string;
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
