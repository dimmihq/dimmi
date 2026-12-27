import { describe, expect, it } from "vitest";

import { cookieHeader, received } from "./cookies";

describe("received", () => {
  it("keeps several cookies joined into one header, dates included", () => {
    const jar = received(
      {},
      "dimmi_session=abc=; Path=/; Expires=Wed, 01 Jan 2098 10:00:00 GMT; HttpOnly, dimmi_device=d1; Max-Age=60",
    );

    expect(jar).toEqual({ dimmi_session: "abc=", dimmi_device: "d1" });
    expect(cookieHeader(jar)).toBe("dimmi_session=abc=; dimmi_device=d1");
  });

  it("forgets expired cookies", () => {
    expect(received({ a: "1", b: "2" }, "a=x; Max-Age=0, b=y; Expires=Thu, 01 Jan 1970 00:00:00 GMT")).toEqual({});
  });

  it("returns the same jar when nothing was set", () => {
    const jar = { a: "1" };

    expect(received(jar, null)).toBe(jar);
  });
});
