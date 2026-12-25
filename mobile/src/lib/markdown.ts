/*
 * Reads the Markdown messages are written in into blocks the app draws
 * with its own text. It covers what dimmi's editor writes: paragraphs,
 * headings, lists, quotes, code, links, pictures and emphasis. Anything
 * else stays as the words it is.
 */
export interface Inline {
  text: string;
  bold?: boolean;
  italic?: boolean;
  strike?: boolean;
  code?: boolean;
  href?: string;
}

export type Block =
  | { kind: "paragraph" | "heading" | "quote"; inlines: Inline[] }
  | { kind: "item"; marker: string; depth: number; inlines: Inline[] }
  | { kind: "code"; text: string }
  | { kind: "rule" };

const tokens =
  /(`+)(.+?)\1|!?\[([^\]]*)\]\(<?([^)\s>]+)>?(?:\s+"[^"]*")?\)|<(https?:\/\/[^>\s]+)>|(https?:\/\/[^\s<>)]*[^\s<>).,;:!?'"])|\*\*(.+?)\*\*|__(.+?)__|~~(.+?)~~|\*([^*\s](?:[^*]*[^*\s])?)\*|(?<![\w])_([^_\s](?:[^_]*[^_\s])?)_(?![\w])/s;

/*
 * safeLink keeps only links that open a page, a mail or a call.
 */
function safeLink(href: string): string | undefined {
  return /^(https?:|mailto:|tel:)/i.test(href) ? href : undefined;
}

function unescaped(text: string): string {
  return text
    .replace(/&nbsp;/g, " ")
    .replace(/&lt;/g, "<")
    .replace(/&gt;/g, ">")
    .replace(/&quot;/g, '"')
    .replace(/&#39;/g, "'")
    .replace(/&amp;/g, "&")
    .replace(/\\([\\`*_{}[\]()#+\-.!~>|])/g, "$1");
}

/*
 * marked reads the one piece of markup the tokens found.
 */
function marked(found: RegExpExecArray, style: Omit<Inline, "text">): Inline[] {
  const [, , code, label, href, angled, bare, strong, strong2, struck, em, em2] = found;
  if (code !== undefined) {
    return [{ ...style, code: true, text: code }];
  }
  if (href !== undefined) {
    const link = safeLink(href);

    return inlinesOf(label || href, link ? { ...style, href: link } : style);
  }
  const address = angled ?? bare;
  if (address !== undefined) {
    return [{ ...style, href: style.href ?? address, text: address }];
  }
  if (struck !== undefined) {
    return inlinesOf(struck, { ...style, strike: true });
  }
  const bold = strong ?? strong2;

  return bold !== undefined
    ? inlinesOf(bold, { ...style, bold: true })
    : inlinesOf(em ?? em2 ?? "", { ...style, italic: true });
}

/*
 * inlinesOf reads the emphasis, code and links in a line of text.
 */
export function inlinesOf(source: string, style: Omit<Inline, "text"> = {}): Inline[] {
  const found = tokens.exec(source);
  if (!found) {
    return source === "" ? [] : [{ ...style, text: unescaped(source) }];
  }
  const before = source.slice(0, found.index);
  const after = source.slice(found.index + found[0].length);
  const escaped = /(?:^|[^\\])\\$/.test(before);
  if (escaped) {
    const cut = found.index + 1;

    return [...inlinesOf(source.slice(0, cut), style), ...inlinesOf(source.slice(cut), style)];
  }

  return [...inlinesOf(before, style), ...marked(found, style), ...inlinesOf(after, style)];
}

/*
 * blockOf reads a line that is a block by itself: a rule, a heading or a
 * list's item.
 */
function blockOf(line: string): Block | null {
  if (/^\s{0,3}([-*_])(\s*\1){2,}\s*$/.test(line)) {
    return { kind: "rule" };
  }
  const heading = /^\s{0,3}#{1,6}\s+(.*?)\s*#*$/.exec(line);
  if (heading) {
    return { kind: "heading", inlines: inlinesOf(heading[1] ?? "") };
  }
  const item = /^(\s*)([-*+]|\d{1,3}[.)])\s+(.*)$/.exec(line);
  if (!item) {
    return null;
  }
  const [, indent = "", marker = "-", text = ""] = item;

  return {
    kind: "item",
    marker: /\d/.test(marker) ? marker.replace(")", ".") : "•",
    depth: Math.min(3, Math.floor(indent.length / 2)),
    inlines: inlinesOf(text.replace(/^\[ \]\s/, "☐ ").replace(/^\[x\]\s/i, "☑ ")),
  };
}

/*
 * textBlocks reads lines outside code. Lines that follow each other make
 * one paragraph or quote.
 */
function textBlocks(lines: string[]): Block[] {
  const blocks: Block[] = [];
  let kind: "paragraph" | "quote" = "paragraph";
  let open: string[] = [];
  const close = () => {
    if (open.length > 0) {
      blocks.push({ kind, inlines: inlinesOf(open.join("\n")) });
      open = [];
    }
  };

  for (const line of lines) {
    const block = blockOf(line);
    if (block || line.trim() === "" || line.trim() === "&nbsp;") {
      close();
      blocks.push(...(block ? [block] : []));
      continue;
    }
    const quote = /^\s{0,3}>\s?(.*)$/.exec(line);
    if ((kind === "quote") !== (quote !== null)) {
      close();
      kind = quote ? "quote" : "paragraph";
    }
    open.push(quote ? (quote[1] ?? "") : line.replace(/\\$/, "").trimEnd());
  }
  close();

  return blocks;
}

export function blocksOf(source: string): Block[] {
  const lines = source
    .replace(/\r\n?/g, "\n")
    .replace(/<br\s*\/?>/gi, "\n")
    .split("\n");
  const blocks: Block[] = [];
  let part: string[] = [];
  let inCode = false;
  const finish = () => {
    if (inCode) {
      blocks.push({ kind: "code", text: part.join("\n") });
    } else {
      blocks.push(...textBlocks(part));
    }
    part = [];
  };

  for (const line of lines) {
    if (/^\s*(```|~~~)/.test(line)) {
      finish();
      inCode = !inCode;
    } else {
      part.push(line);
    }
  }
  finish();

  return blocks;
}
