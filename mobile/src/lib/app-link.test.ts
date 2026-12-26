import { describe, expect, it } from "vitest";

import { readAppLink } from "./app-link";

const server = "https://trydimmi.com";

describe("readAppLink", () => {
  it.each([
    ["/d/acme/inbox/all/conv_01abc", { screen: "conversation", id: "conv_01abc" }],
    ["/d/acme/inbox/all/conv_01abc?message=msg_1#end", { screen: "conversation", id: "conv_01abc" }],
    ["/d/acme/inbox/tickets/tkt_01abc", { screen: "ticket", id: "tkt_01abc" }],
    ["/d/acme/tickets/tkt_01abc", { screen: "ticket", id: "tkt_01abc" }],
    ["/d/acme/tkt_01abc", { screen: "ticket", id: "tkt_01abc" }],
    ["/d/acme/inbox/mine", { screen: "inbox" }],
    ["/d/acme", { screen: "inbox" }],
    ["/d/acme/operator", { screen: "operator" }],
    ["/d/acme/agent?tab=operator", { screen: "operator" }],
  ])("opens %s in the app", (path, place) => {
    expect(readAppLink(server + path, server)).toEqual({ slug: "acme", place });
  });

  it.each([
    "https://trydimmi.com/d/acme/help-center/art_01abc",
    "https://trydimmi.com/docs",
    "https://trydimmi.com.evil.test/d/acme/inbox/all/conv_01abc",
    "https://support.acme.test/d/acme/inbox/all/conv_01abc",
    "mailto:someone@acme.test",
  ])("leaves %s to the browser", (href) => {
    expect(readAppLink(href, server)).toBeNull();
  });
});
