import { describe, expect, it } from "vitest";

import { lookOf } from "./look";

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

  it("makes the product larger without captions under it", () => {
    expect(lookOf("soft", "off", "#2563eb").panel.width).toBeGreaterThan(
      lookOf("soft", "below", "#2563eb").panel.width,
    );
  });
});
