import { describe, expect, it } from "vitest";

import { captionStyle, lookOf } from "./look";

describe("how a video looks", () => {
  it("puts captions on a product that fills the video", () => {
    const look = lookOf("none", "below", "#2563eb");
    expect(look.captions).toBe("box");
    expect(look.panel).toMatchObject({ width: 100, height: 100 });
  });

  it("writes white on a dark brand color and dark on a light one", () => {
    expect(lookOf("brand", "below", "#2563eb").light).toBe(true);
    expect(lookOf("brand", "below", "#facc15").light).toBe(false);
  });

  it("paints captions on the video in the colors that were picked", () => {
    const caption = {
      caption_font: "lora",
      caption_size: "large",
      caption_color: "#111827",
      caption_box: "#fde68a",
    } as const;
    const boxed = captionStyle(lookOf("soft", "box", "#2563eb"), caption);
    expect(boxed).toMatchObject({ color: "#111827", background: "#fde68ae6", fontSize: "2.71cqw" });
    expect(boxed.fontFamily).toContain("Lora");
    const bare = captionStyle(lookOf("soft", "box", "#2563eb"), { ...caption, caption_box: "none" });
    expect(bare.background).toBeUndefined();
    expect(bare.WebkitTextStroke).toContain("#fff");
  });

  it("writes captions below the product in what reads on the background", () => {
    const caption = {
      caption_font: "inter",
      caption_size: "medium",
      caption_color: "#ff0000",
      caption_box: "#0a0e18",
    } as const;
    expect(captionStyle(lookOf("night", "below", "#2563eb"), caption)).toMatchObject({ color: "#fff" });
  });

  it("makes the product larger without captions under it", () => {
    expect(lookOf("soft", "off", "#2563eb").panel.width).toBeGreaterThan(
      lookOf("soft", "below", "#2563eb").panel.width,
    );
  });
});
