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
