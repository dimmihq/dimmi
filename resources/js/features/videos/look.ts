/*
 * How a finished video looks, for the preview in the settings. The
 * backdrops and the rules are the recorder's own
 * (app/integrations/film/style.go and caption_page.go), so what is shown here is what a video
 * gets.
 */
import type { CSSProperties } from "react";

import type { VideoBackdrop, VideoCaptionSize, VideoCaptions } from "@/lib/api/videos";

export const backdropNames: Record<VideoBackdrop, string> = {
  soft: "Soft",
  sunset: "Sunset",
  night: "Night",
  paper: "Paper",
  brand: "Your color",
  none: "None",
};

export const captionNames: Record<VideoCaptions, string> = { below: "Below", box: "On the video", off: "Off" };

export const captionSizeNames: Record<VideoCaptionSize, string> = { small: "Small", medium: "Medium", large: "Large" };

export const NO_CAPTION_BOX = "none";
export const DEFAULT_CAPTION_BOX = "#0a0e18";

const families: Record<string, string> = {
  poppins: "Poppins",
  montserrat: "Montserrat Variable",
  nunito: "Nunito Variable",
  lora: "Lora Variable",
};

/* The typeface of a caption font, in front of the dashboard's own. */
export function fontFamily(font: string): string {
  return [families[font] && `"${families[font]}"`, '"Inter Variable"', "sans-serif"].filter(Boolean).join(",");
}

export interface CaptionLook {
  caption_font: string;
  caption_size: VideoCaptionSize;
  caption_color: string;
  caption_box: string;
}

/* The size of the letters in percent of the video's width. */
const letters: Record<VideoCaptionSize, number> = { small: 1.93, medium: 2.29, large: 2.71 };

/*
 * captionStyle is the CSS of a caption: on the background in a color that
 * reads there, or over the product in the colors that were picked.
 */
export function captionStyle(look: Look, caption: CaptionLook): CSSProperties {
  const size = letters[look.captions === "below" && caption.caption_size === "large" ? "medium" : caption.caption_size];
  const words = { fontFamily: fontFamily(caption.caption_font), fontSize: `${size}cqw`, fontWeight: 600 };
  if (look.captions === "below") {
    return { ...words, color: look.light ? "#fff" : "#0f172a" };
  }
  if (caption.caption_box === NO_CAPTION_BOX) {
    return {
      ...words,
      color: caption.caption_color,
      fontWeight: 700,
      letterSpacing: ".015em",
      paintOrder: "stroke fill",
      WebkitTextStroke: `${size / 7}cqw ${dark(caption.caption_color) ? "#fff" : "#0a0e18"}`,
    };
  }

  return {
    ...words,
    color: caption.caption_color,
    background: `${caption.caption_box}e6`,
    borderRadius: ".83cqw",
    padding: ".32em .75em",
  };
}

const backgrounds: Record<Exclude<VideoBackdrop, "brand">, string> = {
  soft: "radial-gradient(90% 90% at 100% 0%,#dbe7ff 0%,transparent 70%),radial-gradient(90% 90% at 0% 100%,#ece4ff 0%,transparent 70%),#e6eefb",
  sunset: "linear-gradient(135deg,#ffe4d6 0%,#ffd1dc 48%,#e3d4ff 100%)",
  night: "radial-gradient(120% 120% at 15% 0%,#33416b 0%,#172038 48%,#0b1020 100%)",
  paper: "#eef0f3",
  none: "#000",
};

/*
 * dark reports whether white words read better on a color, by the eye's
 * own weights: green looks brightest, blue darkest.
 */
export function dark(hex: string): boolean {
  const part = (from: number) => Number.parseInt(hex.slice(from, from + 2), 16);

  return 0.299 * part(1) + 0.587 * part(3) + 0.114 * part(5) < 150;
}

export interface Look {
  background: string;
  /* Whether words on the background are white. */
  light: boolean;
  captions: VideoCaptions;
  /* Where the product is, in percent of the video. */
  panel: { left: number; top: number; width: number; height: number; round: boolean };
}

/*
 * lookOf is how a video looks with these settings. Nothing is under a
 * product that fills the video, so its captions go on it.
 */
export function lookOf(backdrop: VideoBackdrop, captions: VideoCaptions, accent: string): Look {
  const place = backdrop === "none" && captions === "below" ? "box" : captions;
  const background =
    backdrop === "brand"
      ? `linear-gradient(135deg,rgba(255,255,255,.16),rgba(0,0,0,.14)),${accent}`
      : backgrounds[backdrop];
  const light = backdrop === "night" || backdrop === "none" || (backdrop === "brand" && dark(accent));
  if (backdrop === "none") {
    return { background, light, captions: place, panel: { left: 0, top: 0, width: 100, height: 100, round: false } };
  }
  const panel =
    place === "below"
      ? { left: 6.67, top: 2.96, width: 86.66, height: 86.66, round: true }
      : { left: 5, top: 5, width: 90, height: 90, round: true };

  return { background, light, captions: place, panel };
}
