import { describe, expect, it } from "vitest";

import { forwardingRule, siteHosts } from "./forwarding-rules";

const folder = { path: "/help", forward_to: "https://acme.dimmi.help/help" };

describe("forwardingRule", () => {
  it("forwards the folder and everything under it, keeping the path", () => {
    expect(JSON.parse(forwardingRule("Vercel", folder).code)).toEqual({
      rewrites: [
        { source: "/help", destination: "https://acme.dimmi.help/help" },
        { source: "/help/:path*", destination: "https://acme.dimmi.help/help/:path*" },
      ],
    });
    expect(forwardingRule("Netlify", folder).code).toBe("/help/*  https://acme.dimmi.help/help/:splat  200!");
    expect(forwardingRule("nginx", folder).code).toContain("proxy_pass https://acme.dimmi.help/help/;");
  });

  it("names the folder and its address for every host", () => {
    for (const host of siteHosts) {
      const { code } = forwardingRule(host, folder);
      expect(code).toContain("/help");
      expect(code).toContain("acme.dimmi.help");
    }
  });

  it("sends the Worker's requests to the help center and leaves the rest of the site alone", async () => {
    const source = forwardingRule("Cloudflare Worker", folder).code.replace("export default", "return");
    const sent: string[] = [];
    const fetched = (request: Request) => {
      sent.push(`${request.url} ${request.headers.get("X-Reader-IP")}`);
      return Promise.resolve(new Response("ok"));
    };
    const worker = new Function("fetch", source)(fetched) as { fetch: (request: Request) => Promise<Response> };
    const headers = { "CF-Connecting-IP": "198.51.100.4" };
    await worker.fetch(new Request("https://acme.com/help/articles/x?q=1", { headers }));
    await worker.fetch(new Request("https://acme.com/helpful"));

    expect(sent).toEqual(["https://acme.dimmi.help/help/articles/x?q=1 198.51.100.4", "https://acme.com/helpful null"]);
  });
});
