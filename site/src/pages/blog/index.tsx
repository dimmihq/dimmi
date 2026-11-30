/*
 * Blog index (/blog): a short header, the newest post as a wide feature
 * with its cover, and every other post in a grid of cover cards. Dates and
 * authors live in the page metadata, not on the cards.
 */
import { RiArrowRightLine, RiRssLine } from "@remixicon/react";

import { ButtonLink } from "@/components/base/buttons/button";

import { BlogCover } from "../../blog/blog-cover";
import { type BlogPostSummary, publishedBlogPosts } from "../../blog/posts";
import { Section } from "../../components/container";
import { HELP_URL } from "../../links";
import { FinalCta } from "../../sections/final-cta";

export function BlogIndexPage() {
  const [latest, ...rest] = publishedBlogPosts;

  return (
    <main>
      <Section frameClassName="flex flex-col gap-6 pt-20 pb-10 sm:flex-row sm:items-end sm:justify-between md:pt-24">
        <div className="flex max-w-2xl flex-col gap-4">
          <h1 className="text-[48px] leading-[1.06] font-medium tracking-[-0.03em] text-text-primary max-sm:text-[36px]">
            Blog
          </h1>
          <p className="text-[17px] leading-7 text-pretty text-text-secondary">
            How we{" "}
            <a href="/pricing" className="text-text-primary underline underline-offset-4">
              price
            </a>
            , how we build, and what we learn running support software in the open. For what shipped this week, see our{" "}
            <a href={`${HELP_URL}/changelog`} className="text-text-primary underline underline-offset-4">
              changelog
            </a>
            .
          </p>
        </div>
        <ButtonLink href="/blog/rss.xml" variant="secondary" size="small" leadingIcon={RiRssLine}>
          RSS feed
        </ButtonLink>
      </Section>

      {latest ? (
        <Section frameClassName="pt-0">
          <a
            href={latest.path}
            className="group grid grid-cols-1 items-center gap-8 lg:grid-cols-[1.4fr_1fr] [&>*]:min-w-0"
          >
            <BlogCover post={latest} className="transition-colors group-hover:border-accent-500/50" />
            <div className="flex flex-col gap-4">
              <span className="font-mono text-[12px] leading-5 tracking-[0.04em] text-text-tertiary uppercase">
                Latest post
              </span>
              <h2 className="text-[32px] leading-[1.12] font-medium tracking-[-0.025em] text-balance text-text-primary max-sm:text-[26px]">
                {latest.heading}
              </h2>
              <p className="text-[16px] leading-7 text-pretty text-text-secondary">{latest.description}</p>
              <ReadMore />
            </div>
          </a>
        </Section>
      ) : null}

      {rest.length > 0 ? (
        <Section frameClassName="grid grid-cols-1 gap-x-8 gap-y-12 md:grid-cols-2 lg:grid-cols-3 [&>*]:min-w-0">
          {rest.map((post) => (
            <PostCard key={post.slug} post={post} />
          ))}
        </Section>
      ) : null}

      <FinalCta />
    </main>
  );
}

function PostCard({ post }: { post: BlogPostSummary }) {
  return (
    <a href={post.path} className="group flex flex-col gap-4">
      <BlogCover post={post} className="transition-colors group-hover:border-accent-500/50" />
      <div className="flex flex-col gap-2">
        <h2 className="text-[19px] leading-[1.3] font-medium tracking-[-0.015em] text-balance text-text-primary">
          {post.heading}
        </h2>
        <p className="line-clamp-3 text-[15px] leading-6 text-pretty text-text-secondary">{post.description}</p>
      </div>
      <ReadMore />
    </a>
  );
}

function ReadMore() {
  return (
    <span className="inline-flex items-center gap-1.5 text-[14px] leading-5 font-medium text-text-primary">
      Read the post
      <RiArrowRightLine
        className="size-4 text-foreground-icon-secondary transition-transform group-hover:translate-x-0.5"
        aria-hidden
      />
    </span>
  );
}
