/*
 * The rule a team adds to its own site so a folder of it, such as
 * acme.com/help, shows the help center. Every rule sends the folder and
 * everything under it to the help center's address with the path kept.
 * nginx and Cloudflare also name the reader's address, which Vercel and
 * Netlify send on their own.
 */
export type SiteHost = "Vercel" | "Netlify" | "nginx" | "Cloudflare Worker";

export const siteHosts: SiteHost[] = ["Vercel", "Netlify", "nginx", "Cloudflare Worker"];

export interface ForwardingRule {
  code: string;
  hint: string;
}

export function forwardingRule(host: SiteHost, folder: { path: string; forward_to: string }): ForwardingRule {
  const { path, forward_to: to } = folder;

  switch (host) {
    case "Vercel": {
      const rewrites = [
        { source: path, destination: to },
        { source: `${path}/:path*`, destination: `${to}/:path*` },
      ];

      return { code: JSON.stringify({ rewrites }, null, 2), hint: "Add this to vercel.json, then deploy." };
    }
    case "Netlify":
      return {
        code: `${path}/*  ${to}/:splat  200!`,
        hint: "Add this line at the top of your _redirects file, then deploy.",
      };
    case "nginx":
      return { code: nginx(path, to), hint: "Add this to your site's server block, then reload nginx." };
    case "Cloudflare Worker":
      return { code: worker(path, to), hint: `Deploy this Worker on the route yoursite.com${path}*.` };
  }
}

function nginx(path: string, to: string): string {
  const pass = (address: string) => `  proxy_pass ${address};
  proxy_set_header Host ${new URL(to).host};
  proxy_set_header X-Reader-IP $remote_addr;
  proxy_ssl_server_name on;`;

  return `location = ${path} {
${pass(to)}
}
location ^~ ${path}/ {
${pass(`${to}/`)}
}`;
}

function worker(path: string, to: string): string {
  return `const folder = "${path}";
const helpCenter = "${to}";

export default {
  async fetch(request) {
    const url = new URL(request.url);
    if (url.pathname !== folder && !url.pathname.startsWith(folder + "/")) {
      return fetch(request);
    }
    const target = helpCenter + url.pathname.slice(folder.length) + url.search;
    const forwarded = new Request(target, request);
    forwarded.headers.set("X-Reader-IP", request.headers.get("CF-Connecting-IP") ?? "");
    return fetch(forwarded, { redirect: "manual" });
  },
};`;
}
