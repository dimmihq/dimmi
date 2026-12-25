/*
 * videosIn lists the videos kept by dimmi that the texts play, once each,
 * in the order a reader meets them.
 */
export function videosIn(texts: string[]): { src: string; title: string }[] {
  const seen = new Map<string, string>();
  for (const text of texts) {
    for (const [, title = "", src = ""] of text.matchAll(
      /::embed\[((?:\\.|[^\]\\])*)\]\{src="(\/help-videos\/[\w-]+\.mp4)"\}/g,
    )) {
      if (!seen.has(src)) {
        seen.set(src, title.replace(/\\(.)/g, "$1"));
      }
    }
  }

  return [...seen].map(([src, title]) => ({ src, title }));
}

/*
 * picturesIn lists the pictures kept by dimmi that the texts show, once
 * each, in the order a reader meets them. Pictures hosted elsewhere are
 * left out, so looking at a suggestion never calls another site.
 */
export function picturesIn(texts: string[]): { src: string; alt: string }[] {
  const seen = new Map<string, string>();
  for (const text of texts) {
    for (const [, alt = "", src = ""] of text.matchAll(/!\[([^\]]*)\]\((\/help-images\/[\w-]+\.\w+)/g)) {
      if (!seen.has(src)) {
        seen.set(src, alt);
      }
    }
  }

  return [...seen].map(([src, alt]) => ({ src, alt }));
}
