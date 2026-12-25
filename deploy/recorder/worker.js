/*
 * Runs dimmi-recorder on Cloudflare Containers. Every job gets a machine of
 * its own, named by the job, so videos never share a processor and a busy
 * day starts more machines instead of a queue. dimmi deletes a job when it
 * has its video, and the machine stops with it.
 *
 * The token is checked here too: a stranger's request starts no machine.
 */
import { DurableObject } from "cloudflare:workers";

const PORT = 8090;
/* dimmi asks for a job every few seconds, so a quiet machine was given up on. */
const IDLE_MS = 5 * 60_000;
const READY_TRIES = 160;
const READY_EVERY_MS = 500;

export class Recorder extends DurableObject {
  constructor(ctx, env) {
    super(ctx, env);
    if (ctx.container?.running) ctx.blockConcurrencyWhile(() => ctx.container.setInactivityTimeout(IDLE_MS));
  }

  async fetch(request) {
    const { container } = this.ctx;
    const leaves = request.method === "DELETE";
    const { pathname } = new URL(request.url);
    if (!container.running) {
      if (leaves) return new Response(null, { status: 204 });
      /* Only what is handed in starts a machine: a video of slides needs no recording first. */
      if (request.method !== "PUT" || !/^\/jobs\/[^/]+(\/video)?$/.test(pathname)) {
        return Response.json({ message: "there is no such job" }, { status: 404 });
      }
      container.start({ enableInternet: true, env: { DIMMI_RECORDER_TOKEN: this.env.RECORDER_TOKEN } });
      await container.setInactivityTimeout(IDLE_MS);
      this.ctx.waitUntil(container.monitor().catch((error) => console.error("the recorder stopped", error)));
    }
    if (leaves) {
      await container.destroy();
      return new Response(null, { status: 204 });
    }
    const port = container.getTcpPort(PORT);
    if (!(await ready(port))) return Response.json({ message: "the machine did not start" }, { status: 503 });
    /* Only what the recorder reads: Cloudflare refuses the whole set of headers with its error 1042. */
    const headers = new Headers();
    for (const name of ["Authorization", "Content-Type"]) {
      if (request.headers.has(name)) headers.set(name, request.headers.get(name));
    }
    return port.fetch(`http://recorder${pathname}`, { method: request.method, headers, body: request.body });
  }
}

async function ready(port) {
  for (let i = 0; i < READY_TRIES; i++) {
    try {
      const answer = await port.fetch("http://recorder/up");
      if (answer.ok) return true;
    } catch {
      /* It is not listening yet. */
    }
    await new Promise((resolve) => setTimeout(resolve, READY_EVERY_MS));
  }
  return false;
}

async function allowed(request, token) {
  if (!token) return false;
  const digest = (text) => crypto.subtle.digest("SHA-256", new TextEncoder().encode(text));
  const [given, expected] = await Promise.all([
    digest(request.headers.get("Authorization") ?? ""),
    digest(`Bearer ${token}`),
  ]);
  return crypto.subtle.timingSafeEqual(given, expected);
}

export default {
  async fetch(request, env) {
    if (!(await allowed(request, env.RECORDER_TOKEN))) return new Response(null, { status: 401 });
    const job = new URL(request.url).pathname.match(/^\/jobs\/([0-9a-f-]{36})(\/|$)/)?.[1];
    if (!job) return new Response(null, { status: 404 });
    return env.RECORDER.get(env.RECORDER.idFromName(job)).fetch(request);
  },
};
