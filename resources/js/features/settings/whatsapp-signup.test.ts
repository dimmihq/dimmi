import { describe, expect, it } from "vitest";

import { fromFacebook } from "./whatsapp-signup";

describe("fromFacebook", () => {
  it("takes Meta's own origins", () => {
    expect(fromFacebook("https://www.facebook.com")).toBe(true);
    expect(fromFacebook("https://business.facebook.com")).toBe(true);
    expect(fromFacebook("https://facebook.com")).toBe(true);
  });

  it("turns away look-alike hosts and plain http", () => {
    expect(fromFacebook("https://evilfacebook.com")).toBe(false);
    expect(fromFacebook("https://facebook.com.evil.test")).toBe(false);
    expect(fromFacebook("http://www.facebook.com")).toBe(false);
    expect(fromFacebook("null")).toBe(false);
  });
});
