/*
 * A post's cover: one pattern for every post, so the blog reads as a set.
 * The site's grid-lined panel, a soft accent glow, and a real product
 * screenshot rising from the bottom edge. A post picks
 * its screenshot with `cover` in its front matter.
 */
import { cx } from "@/utils/cx";

import { ProductShot } from "../components/product-shot";
import type { BlogPostSummary } from "./posts";

export function BlogCover({ post, className }: { post: BlogPostSummary; className?: string }) {
  return (
    <div
      className={cx(
        "relative aspect-[16/9] overflow-hidden rounded-xl border border-separator-border bg-background-secondary-default",
        className,
      )}
    >
      <div
        aria-hidden
        className="pointer-events-none absolute inset-0 opacity-70 [background-image:linear-gradient(var(--color-separator-border)_1px,transparent_1px),linear-gradient(90deg,var(--color-separator-border)_1px,transparent_1px)] [background-size:40px_40px] [mask-image:radial-gradient(80%_70%_at_50%_0%,black,transparent)]"
      />
      <div
        aria-hidden
        className="pointer-events-none absolute -top-1/3 left-1/2 h-2/3 w-2/3 -translate-x-1/2 rounded-full bg-accent-500/20 blur-3xl"
      />
      <div className="absolute inset-x-[8%] top-[22%] bottom-0">
        <ProductShot name={post.cover} alt={post.coverAlt} bleed />
      </div>
    </div>
  );
}
