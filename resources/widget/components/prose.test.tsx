import { beforeAll, vi } from "vitest";
import { playFilms } from "../lib/films";
import { loadThread } from "../lib/threads";
import { Prose } from "./prose";

describe("prose", () => {
  beforeAll(async () => {
    const root = document.createElement("div").attachShadow({ mode: "open" });
    root.adoptedStyleSheets = [];
    await loadThread(root);
  });

  it("colors code that comes with tokens and escapes every token", () => {
    const html = String(
      <Prose
        blocks={[
          {
            kind: "code",
            text: 'const a = "<b>"',
            tokens: [{ class: "keyword", text: "const" }, { text: " a = " }, { class: "string", text: '"<b>"' }],
          },
        ]}
      />,
    );

    expect(html).toContain('<span class="keyword">const</span>');
    expect(html).toContain("<span> a = </span>");
    expect(html).toContain('<span class="string">&quot;&lt;b&gt;&quot;</span>');
  });

  it("shows code without tokens as plain text", () => {
    const html = String(<Prose blocks={[{ kind: "code", text: "plain <code>" }]} />);

    expect(html).toContain("<pre><code><span>plain &lt;code&gt;</span></code></pre>");
  });
});

describe("article blocks", () => {
  it("opens an embed on its own site and a button as a link", () => {
    const html = String(
      <Prose
        blocks={[
          { kind: "embed", text: "Setup tour", url: "https://www.youtube.com/watch?v=dQw4w9WgXcQ" },
          { kind: "button", text: "Start", url: "https://example.com/start" },
        ]}
      />,
    );

    expect(html).toContain(
      'href="https://www.youtube.com/watch?v=dQw4w9WgXcQ" target="_blank" rel="noopener noreferrer"',
    );
    expect(html).toContain("<small>www.youtube.com</small>");
    expect(html).toContain('<a class="button primary" href="https://example.com/start"');
  });

  it("plays a video dimmi made in place", () => {
    const url = "https://acme.dimmi.help/help-videos/0198f0a2-7c11-7a34-9d52-3f1c2b7a9e10";
    const html = String(<Prose blocks={[{ kind: "embed", text: "Share a board", url: `${url}.mp4` }]} />);

    expect(html).toContain(`<video class="film" src="${url}.mp4" poster="${url}.jpg" aria-label="Share a board"`);
    expect(html).toContain('<div hidden><a class="row embed"');
  });

  it("links to the video until the chunk that plays it has arrived", async () => {
    vi.resetModules();
    const early = await import("./prose");
    const url = "https://acme.dimmi.help/help-videos/0198f0a2-7c11-7a34-9d52-3f1c2b7a9e10.mp4";

    const html = String(<early.Prose blocks={[{ kind: "embed", text: "Share a board", url }]} />);

    expect(html).not.toContain("<video");
    expect(html).toContain('<a class="row embed"');

    const root = document.createElement("div");
    root.innerHTML = html;
    playFilms(root);
    expect(root.querySelector("video")?.getAttribute("src")).toBe(url);
    expect(root.querySelector("video")?.getAttribute("aria-label")).toBe("Share a board");
    expect(root.querySelector("a.embed")?.closest("[hidden]")).not.toBeNull();
  });

  it("shows the link when the page around it refuses the video", () => {
    const root = document.createElement("div");
    const url = "https://acme.dimmi.help/help-videos/0198f0a2-7c11-7a34-9d52-3f1c2b7a9e10.mp4";
    root.innerHTML = String(<Prose blocks={[{ kind: "embed", text: "Share a board", url }]} />);
    playFilms(root);
    root.querySelector("track")?.dispatchEvent(new Event("error"));
    expect(root.querySelector("video")).not.toBeNull();

    root.querySelector("video")?.dispatchEvent(new Event("error"));

    expect(root.querySelector("video")).toBeNull();
    expect(root.querySelector("a.embed")?.closest("[hidden]")).toBeNull();
  });

  it("keeps a link that is not a web address inert", () => {
    const html = String(
      <Prose
        blocks={[
          { kind: "embed", text: "x", url: "javascript:alert(1)" },
          { kind: "button", text: "y", url: "data:text/html,hi" },
        ]}
      />,
    );

    expect(html).not.toContain("javascript:");
    expect(html).not.toContain("data:");
    expect(html).toContain("<p>x</p>");
  });

  it("draws a details block with its own blocks inside", () => {
    const html = String(
      <Prose blocks={[{ kind: "details", text: "Refunds?", blocks: [{ kind: "p", text: "Five <days>" }] }]} />,
    );

    expect(html).toContain('<details class="details"><summary>');
    expect(html).toContain("<span>Refunds?</span></summary><p>Five &lt;days&gt;</p></details>");
  });
});
