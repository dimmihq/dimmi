/*
 * A blog post (/blog/<slug>): a centered header with the post's answer as
 * its lede, the author and publish date, the cover, then the MDX body in
 * one readable column.
 */
import { RiArrowLeftLine } from "@remixicon/react";

import { getAuthor } from "../../authors";
import { BlogCover } from "../../blog/blog-cover";
import {
  MdxA,
  MdxBlockquote,
  MdxCode,
  MdxH2,
  MdxH3,
  MdxLi,
  MdxOl,
  MdxP,
  MdxPre,
  MdxProductShot,
  MdxStrong,
  MdxUl,
} from "../../blog/mdx-components";
import { type BlogMdxComponents, findBlogPost } from "../../blog/posts";
import { Section } from "../../components/container";
import { FinalCta } from "../../sections/final-cta";

const BLOG_MDX_COMPONENTS = {
  h2: MdxH2,
  h3: MdxH3,
  p: MdxP,
  ul: MdxUl,
  ol: MdxOl,
  li: MdxLi,
  a: MdxA,
  strong: MdxStrong,
  code: MdxCode,
  pre: MdxPre,
  blockquote: MdxBlockquote,
  ProductShot: MdxProductShot,
} as unknown as BlogMdxComponents;

function formatDate(iso: string): string {
  const parsed = new Date(`${iso}T00:00:00Z`);
  if (Number.isNaN(parsed.getTime())) {
    return iso;
  }
  return parsed.toLocaleDateString("en-US", { month: "long", day: "numeric", year: "numeric", timeZone: "UTC" });
}

function initials(name: string): string {
  return name
    .split(/\s+/)
    .map((part) => part[0] ?? "")
    .join("")
    .slice(0, 2)
    .toUpperCase();
}

export function BlogPostPage({ path }: { path?: string }) {
  const slug = (path ?? "").replace(/^\/blog\//, "").replace(/\/+$/, "");
  const post = findBlogPost(slug);
  if (!post) {
    return null;
  }

  const Content = post.Component;
  const author = getAuthor(post.meta.author);

  return (
    <main>
      <section className="relative bg-background-full">
        <div className="relative mx-auto w-full max-w-[1200px] overflow-hidden border-x border-separator-border">
          <div
            aria-hidden
            className="pointer-events-none absolute inset-0 opacity-60 [background-image:linear-gradient(var(--color-separator-border)_1px,transparent_1px),linear-gradient(90deg,var(--color-separator-border)_1px,transparent_1px)] [background-size:64px_64px] [mask-image:radial-gradient(60%_50%_at_50%_30%,black,transparent)]"
          />
          <div className="relative flex flex-col items-center gap-6 px-5 pt-20 pb-12 text-center sm:px-12 md:pt-28">
            <nav aria-label="Breadcrumb" className="flex items-center gap-2 text-[13px] leading-5 text-text-tertiary">
              <a href="/" className="transition-colors hover:text-text-primary">
                Home
              </a>
              <span aria-hidden>/</span>
              <a href="/blog" className="transition-colors hover:text-text-primary">
                Blog
              </a>
            </nav>
            <h1 className="max-w-3xl text-[52px] leading-[1.06] font-medium tracking-[-0.035em] text-balance text-text-primary max-md:text-[40px] max-sm:text-[32px]">
              {post.heading}
            </h1>
            <p className="max-w-2xl text-[18px] leading-7 text-pretty text-text-secondary">{post.meta.answer}</p>
            <div className="mt-2 flex items-center gap-3 text-start">
              <span
                aria-hidden
                className="flex size-9 items-center justify-center rounded-full bg-accent-500/15 text-[13px] font-medium text-accent-700 dark:text-accent-300"
              >
                {initials(author.name)}
              </span>
              <div className="flex flex-col">
                <span className="text-[14px] leading-5 font-medium text-text-primary">{author.name}</span>
                <span className="text-[13px] leading-5 text-text-tertiary">
                  {author.role} · <time dateTime={post.meta.published}>{formatDate(post.meta.published)}</time>
                </span>
              </div>
            </div>
          </div>
          <div className="relative px-5 pb-12 sm:px-12">
            <BlogCover post={post} className="mx-auto max-w-4xl" />
          </div>
        </div>
      </section>

      <Section frameClassName="flex justify-center">
        <div className="w-full max-w-[680px]">
          <Content components={BLOG_MDX_COMPONENTS} />
          <a
            href="/blog"
            className="mt-12 inline-flex items-center gap-1.5 text-[14px] leading-5 font-medium text-text-secondary transition-colors hover:text-text-primary"
          >
            <RiArrowLeftLine className="size-4" aria-hidden />
            All posts
          </a>
        </div>
      </Section>

      <FinalCta />
    </main>
  );
}
