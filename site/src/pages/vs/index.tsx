/*
 * The comparison hub (`/vs`): a centered hero like the comparison pages, a
 * card for each one, so a visitor can pick where to start. The cost bars
 * live on /pricing, which the hero links to.
 */
import { RiArrowRightLine, RiCheckLine } from "@remixicon/react";

import { ButtonLink } from "@/components/base/buttons/button";

import { Intro, Section, Tag } from "../../components/container";
import { APP_URL } from "../../links";
import { FREE_CONVERSATIONS } from "../../pricing/prices";
import { FinalCta } from "../../sections/final-cta";

export type ComparisonCard = {
  href: string;
  rival: string;
  summary: string;
};

/*
 * Every comparison we write. Cards link to their pages even before those
 * pages ship, so each one goes live as its page merges.
 */
const COMPARISONS: ComparisonCard[] = [
  {
    href: "/vs/intercom",
    rival: "Intercom",
    summary:
      "Free seats and AI at $0.06 to $0.10 a conversation, against $29 to $132 a seat plus $0.99 for each Fin resolution.",
  },
  {
    href: "/vs/chatwoot",
    rival: "Chatwoot",
    summary:
      "Unlimited seats and AI that takes action in your own systems, against $19 to $99 a seat on Chatwoot Cloud.",
  },
  {
    href: "/vs/zendesk",
    rival: "Zendesk",
    summary: "Free seats and every feature on every plan, against $69 to $149 a seat and $2 per automated resolution.",
  },
  {
    href: "/vs/help-scout",
    rival: "Help Scout",
    summary:
      "Unlimited seats and AI at $0.06 to $0.10 a conversation, against $25 to $45 a user and $0.75 per AI resolution.",
  },
  {
    href: "/vs/front",
    rival: "Front",
    summary:
      "Free seats and AI priced with the conversation, against $25 to $105 a seat plus $0.39 per Autopilot conversation.",
  },
  {
    href: "/vs/freshdesk",
    rival: "Freshdesk",
    summary:
      "Free seats and AI priced per conversation, against $19 to $89 a seat plus $49 per 100 Freddy AI sessions.",
  },
  {
    href: "/vs/crisp",
    rival: "Crisp",
    summary:
      "Unlimited seats and AI priced per conversation, against plans from $45 to $295 a month that cap AI credits.",
  },
  {
    href: "/vs/tawk-to",
    rival: "tawk.to",
    summary:
      "AI agents that follow your procedures and take action, against free chat with AI sold as a $29 monthly add-on.",
  },
  {
    slug: "crisp",
    href: "/vs/crisp",
    rival: "Crisp",
    headline: "dimmi vs Crisp",
    summary:
      "Compare Crisp's flat workspace seat caps ($45 to $295 + $10 extra seats) against unlimited free seats, ticketing, and BYO AI keys.",
    keyDiff: "Unlimited seats · tickets included",
    tone: "#1972f5",
  },
  {
    slug: "tawk-to",
    href: "/vs/tawk-to",
    rival: "Tawk.to",
    headline: "dimmi vs Tawk.to",
    summary:
      "Compare free live chat + $29 branding and AI add-ons against MIT open-source self-hosting, BYO LLM keys, help center, and changelog.",
    keyDiff: "BYO AI keys · MIT self-hosted",
    tone: "#03a84e",
  },
];

export function VsHubPage() {
  return (
    <main>
      <section className="relative bg-background-full">
        <div className="relative mx-auto w-full max-w-[1200px] overflow-hidden border-x border-separator-border">
          <div
            aria-hidden
            className="pointer-events-none absolute inset-0 opacity-60 [background-image:linear-gradient(var(--color-separator-border)_1px,transparent_1px),linear-gradient(90deg,var(--color-separator-border)_1px,transparent_1px)] [background-size:64px_64px] [mask-image:radial-gradient(60%_50%_at_50%_30%,black,transparent)]"
          />
          <div className="relative flex flex-col items-center gap-6 px-5 pt-20 pb-16 text-center sm:px-12 md:pt-28">
            <nav aria-label="Breadcrumb" className="flex items-center gap-2 text-[13px] leading-5 text-text-tertiary">
              <a href="/" className="transition-colors hover:text-text-primary">
                Home
              </a>
              <span aria-hidden>/</span>
              <span className="text-text-secondary" aria-current="page">
                Compare
              </span>
            </nav>
            <Tag className="self-center">Compare</Tag>
            <h1 className="max-w-3xl text-[60px] leading-[1.04] font-medium tracking-[-0.035em] text-balance text-text-primary max-md:text-[46px] max-sm:text-[36px]">
              See how dimmi stacks up against the tool you use now.
            </h1>
            <p className="max-w-2xl text-[18px] leading-7 text-pretty text-text-secondary">
              Each comparison puts the prices side by side, shows what you get for them, and explains how to move over.
              Pick the one you're weighing up.
            </p>
            <div className="mt-2 flex flex-wrap justify-center gap-3">
              <ButtonLink href={`${APP_URL}/signup`} trailingIcon={RiArrowRightLine}>
                Start free, no card
              </ButtonLink>
              <ButtonLink href="/pricing" variant="secondary">
                See pricing
              </ButtonLink>
            </div>
            <ul className="mt-1 flex flex-wrap justify-center gap-x-6 gap-y-2 text-[15px] leading-6 text-text-primary">
              {["Unlimited seats", `First ${FREE_CONVERSATIONS} free, every month`, "Free to self-host"].map((item) => (
                <li key={item} className="inline-flex items-center gap-1.5">
                  <RiCheckLine className="size-4 text-accent-600 dark:text-accent-400" aria-hidden />
                  {item}
                </li>
              ))}
            </ul>
          </div>
        </div>
      </section>

      <Section frameClassName="flex flex-col gap-12">
        <Intro
          title="Pick a comparison."
          body="Each one covers prices, the features you'd pay extra for elsewhere, and free help moving over."
        />
        <div className="grid grid-cols-1 gap-6 md:grid-cols-2 [&>*]:min-w-0">
          {COMPARISONS.map((card) => (
            <a
              key={card.href}
              href={card.href}
              className="group flex flex-col justify-between gap-6 rounded-xl border border-separator-border bg-background-full p-6 transition-colors hover:border-accent-500/50"
            >
              <div className="flex flex-col gap-2">
                <h2 className="text-[22px] leading-7 font-medium tracking-[-0.02em] text-text-primary">
                  dimmi vs {card.rival}
                </h2>
                <p className="text-[15px] leading-6 text-pretty text-text-secondary">{card.summary}</p>
              </div>
              <span className="inline-flex items-center gap-1.5 text-[14px] leading-5 font-medium text-text-primary">
                Read the comparison
                <RiArrowRightLine
                  className="size-4 text-foreground-icon-secondary transition-transform group-hover:translate-x-0.5"
                  aria-hidden
                />
              </span>
            </a>
          ))}
        </div>
      </Section>

      <FinalCta />
    </main>
  );
}
