/*
 * dimmi vs Intercom (`/vs/intercom`). A centered hero over the real inbox,
 * a row-by-row comparison, the pricing page's bar comparison narrowed to
 * Intercom, what dimmi adds on top, free migration, and the questions a
 * buyer asks before switching.
 */
import { RiArrowRightLine, RiChat3Line, RiCheckLine, RiGithubFill } from "@remixicon/react";
import type { MouseEvent } from "react";

import { ButtonLink } from "@/components/base/buttons/button";

import { Intro, MonoLink, Panel, Section, Tag } from "../../components/container";
import { Questions } from "../../components/product-page";
import { ProductShot } from "../../components/product-shot";
import { APP_URL, GITHUB_URL } from "../../links";
import { CompareBars } from "../../pricing/comparison";
import { FREE_CONVERSATIONS } from "../../pricing/prices";
import { FinalCta } from "../../sections/final-cta";
import type { SHOTS } from "../../shots";

const MIGRATION_ASK = "I need help moving from Intercom.";

const MOVE_STEPS = [
  {
    title: "Ask in the chat",
    body: "Tell our agent you're moving from Intercom, and it sets up the move with you.",
  },
  {
    title: "Your history comes across",
    body: "Conversations, customers, tickets, help articles, and macros. Nothing emails your customers.",
  },
  {
    title: "Switch when you're ready",
    body: "Keep Intercom running while your team settles in, then swap the chat on your site.",
  },
];

/*
 * openMigrationChat opens dimmi's own messenger with the ask already sent,
 * so the agent picks it up. Where no messenger loads (local builds,
 * staging), the link goes to the migration guide instead.
 */
function openMigrationChat(event: MouseEvent) {
  const messenger = (window as unknown as { Dimmi?: (name: string, ...args: unknown[]) => void }).Dimmi;
  if (messenger) {
    event.preventDefault();
    messenger("ask", MIGRATION_ASK);
  }
}

type Cell = { value: string; note: string };

const ROWS: { label: string; dimmi: Cell; intercom: Cell }[] = [
  {
    label: "Best for",
    dimmi: { value: "Software teams", note: "Every channel, AI, and the whole team in one inbox" },
    intercom: { value: "Teams deep in Intercom", note: "Built around its app store and add-ons" },
  },
  {
    label: "Seats",
    dimmi: { value: "Free, unlimited", note: "Engineers and founders join at no cost" },
    intercom: { value: "$29, $85, or $132 a seat", note: "Billed yearly" },
  },
  {
    label: "Free plan",
    dimmi: { value: `${FREE_CONVERSATIONS} conversations a month`, note: "Every feature, no card" },
    intercom: { value: "14-day trial", note: "Then a paid plan" },
  },
  {
    label: "AI agent",
    dimmi: { value: "$0.06 to $0.10 a conversation", note: "Cheaper as you grow, less with your own key" },
    intercom: { value: "$0.99 per Fin resolution", note: "On top of seats" },
  },
  {
    label: "WhatsApp",
    dimmi: { value: "Included, no markup", note: "Meta bills you for messages directly" },
    intercom: { value: "Paid channel", note: "Messages billed through Intercom" },
  },
  {
    label: "Your own AI key",
    dimmi: { value: "OpenAI, Anthropic, and more", note: "Your provider bills you for tokens" },
    intercom: { value: "Not offered", note: "Fin runs on Intercom's models" },
  },
  {
    label: "Workflows and SLAs",
    dimmi: { value: "Every workspace", note: "Round robin and business hours too" },
    intercom: { value: "From $85 a seat", note: "SLAs need Expert at $132" },
  },
  {
    label: "SAML SSO",
    dimmi: { value: "Every workspace", note: "Audit logs included" },
    intercom: { value: "Expert, $132 a seat", note: "Billed yearly" },
  },
  {
    label: "AI for teammates",
    dimmi: { value: "Operator, included", note: "Briefs threads and drafts replies" },
    intercom: { value: "Copilot, $29 a seat", note: "Add-on, per teammate" },
  },
  {
    label: "Feedback and changelog",
    dimmi: { value: "Built in", note: "Voters hear back when you ship" },
    intercom: { value: "No voting boards", note: "Needs a separate tool" },
  },
  {
    label: "Hosting",
    dimmi: { value: "Our cloud or your server", note: "MIT licensed, same code either way" },
    intercom: { value: "Intercom's cloud", note: "Closed source" },
  },
];

const EXTRAS: { title: string; body: string; shot: keyof typeof SHOTS; alt: string }[] = [
  {
    title: "Your own model key",
    body: "Connect OpenAI or Anthropic, and AI conversations bill at the human rate. That's 50% to 83% off the AI price.",
    shot: "vs-byo-key",
    alt: "dimmi AI providers settings with managed models connected and a button to add your own provider key",
  },
  {
    title: "Operator for every teammate",
    body: "Ask Operator to sum up a 40-message thread or draft the reply. Every teammate gets it, with no seat add-on.",
    shot: "inbox-operator",
    alt: "Operator panel in the dimmi inbox summing up a long customer thread",
  },
  {
    title: "Procedures the agent follows",
    body: "Write your refund policy in plain English. The agent checks your rules and asks a teammate before anything it can't undo.",
    shot: "procedure",
    alt: "A dimmi procedure for refunding a duplicate charge, written as plain steps",
  },
];

const QUESTIONS = [
  {
    question: "Can dimmi replace Intercom for my team?",
    answer:
      "For a software company running chat, email, Slack, WhatsApp, tickets, a help center, and an AI agent, it can. You can bring your history over and keep Intercom running until you're happy.",
  },
  {
    question: "Why does Fin cost more as it gets better?",
    answer:
      "Intercom charges $0.99 each time Fin resolves a chat, on top of your seats. A better agent resolves more chats, so the bill grows with it. We price the conversation, whoever answers it.",
  },
  {
    question: "What does my own AI key change?",
    answer:
      "Add an OpenAI, Anthropic, or compatible key, and your provider bills you for tokens directly. On dimmi Cloud, those AI conversations then cost the same as the ones your team answers.",
  },
  {
    question: "Is the migration really free?",
    answer:
      "Yes, on dimmi Cloud and on your own server. The CLI is open source, and if you'd like a hand, email us and we'll plan the move with you.",
  },
  {
    question: "Will I lose my Intercom history?",
    answer:
      "You keep it. The CLI copies conversations, customers, tickets, help articles, and macros. Nothing it brings over emails a customer, starts a workflow, or wakes the AI agent.",
  },
  {
    question: "Can I run both while my team tries dimmi?",
    answer:
      "Yes. Import once, keep Intercom live, and run the import again on the day you switch. It picks up where it stopped and never brings the same record twice.",
  },
  {
    question: "How long does a big workspace take to move?",
    answer:
      "A few years of history can take a few hours. You can stop the import whenever you like and start it again later, and it carries on from where it left off.",
  },
];

export function VsIntercomPage() {
  return (
    <main>
      <section className="relative bg-background-full">
        <div className="relative mx-auto w-full max-w-[1200px] overflow-hidden border-x border-separator-border">
          <div
            aria-hidden
            className="pointer-events-none absolute inset-0 opacity-60 [background-image:linear-gradient(var(--color-separator-border)_1px,transparent_1px),linear-gradient(90deg,var(--color-separator-border)_1px,transparent_1px)] [background-size:64px_64px] [mask-image:radial-gradient(60%_50%_at_50%_30%,black,transparent)]"
          />
          <div className="relative flex flex-col items-center gap-6 px-5 pt-20 pb-14 text-center sm:px-12 md:pt-28">
            <nav aria-label="Breadcrumb" className="flex items-center gap-2 text-[13px] leading-5 text-text-tertiary">
              <a href="/" className="transition-colors hover:text-text-primary">
                Home
              </a>
              <span aria-hidden>/</span>
              <a href="/compare" className="transition-colors hover:text-text-primary">
                Compare
              </a>
              <span aria-hidden>/</span>
              <span className="text-text-secondary" aria-current="page">
                dimmi vs Intercom
              </span>
            </nav>
            <Tag className="self-center">dimmi vs Intercom</Tag>
            <h1 className="max-w-3xl text-[60px] leading-[1.04] font-medium tracking-[-0.035em] text-balance text-text-primary max-md:text-[46px] max-sm:text-[36px]">
              The open-source Intercom alternative with free seats.
            </h1>
            <p className="max-w-2xl text-[18px] leading-7 text-pretty text-text-secondary">
              dimmi puts every channel in one inbox, with an AI agent at $0.06 to $0.10 a conversation instead of $0.99
              a resolution. Bring your Intercom history over for free.
            </p>
            <div className="mt-2 flex flex-wrap justify-center gap-3">
              <ButtonLink href={`${APP_URL}/signup`} trailingIcon={RiArrowRightLine}>
                Start free, no card
              </ButtonLink>
              <ButtonLink href="#migrate" variant="secondary">
                How the move works
              </ButtonLink>
            </div>
            <ul className="mt-1 flex flex-wrap justify-center gap-x-6 gap-y-2 text-[15px] leading-6 text-text-primary">
              {["Unlimited seats", `First ${FREE_CONVERSATIONS} free, every month`, "Free migration"].map((item) => (
                <li key={item} className="inline-flex items-center gap-1.5">
                  <RiCheckLine className="size-4 text-accent-600 dark:text-accent-400" aria-hidden />
                  {item}
                </li>
              ))}
            </ul>
          </div>
          <Panel className="mx-5 px-5 pt-10 sm:mx-12 sm:px-10">
            <ProductShot
              name="inbox"
              alt="dimmi shared inbox with live customer conversations, the customer's details, and teammate controls"
              bleed
            />
          </Panel>
        </div>
      </section>

      <Section frameClassName="flex flex-col gap-12">
        <Intro
          title="dimmi and Intercom, row by row."
          body="Intercom keeps workflows, SLAs, and SSO for its pricier seats. We put them in every workspace, including the free one."
        />
        <div className="overflow-x-auto rounded-xl border border-separator-border">
          <table className="w-full min-w-[640px] table-fixed border-collapse text-left">
            <colgroup>
              <col className="w-[24%]" />
              <col />
              <col />
            </colgroup>
            <thead>
              <tr className="border-b border-separator-border">
                <th className="px-5 py-4" aria-label="Feature" />
                <th className="bg-background-secondary-default/60 px-5 py-4 text-[15px] font-medium text-text-primary">
                  dimmi
                </th>
                <th className="px-5 py-4 text-[15px] font-medium text-text-secondary">Intercom</th>
              </tr>
            </thead>
            <tbody>
              {ROWS.map((row) => (
                <tr key={row.label} className="border-b border-separator-border last:border-b-0">
                  <th scope="row" className="px-5 py-4 align-top text-[14px] leading-6 font-medium text-text-secondary">
                    {row.label}
                  </th>
                  <td className="bg-background-secondary-default/60 px-5 py-4 align-top">
                    <CellText cell={row.dimmi} own />
                  </td>
                  <td className="px-5 py-4 align-top">
                    <CellText cell={row.intercom} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <p className="text-[13px] leading-5 text-text-tertiary">
          Intercom prices from intercom.com/pricing, checked November 27, 2026, a month and billed yearly.
        </p>
      </Section>

      <Section frameClassName="flex flex-col gap-12">
        <Intro
          title="Stop paying $0.99 every time Fin closes a chat."
          body="Pick your monthly volume. Intercom's number is Essential at $29 a seat, plus Fin on 6 in 10 of the chats it answers."
        />
        <div className="mx-auto w-full max-w-4xl">
          <CompareBars only="Intercom" />
        </div>
        <div className="flex flex-wrap items-center justify-center gap-6">
          <MonoLink href="/pricing">See the full price book</MonoLink>
        </div>
      </Section>

      <Section frameClassName="flex flex-col gap-12">
        <Intro
          title="More than Intercom, for less."
          body="A few things you'd pay extra for at Intercom, or can't get there at all, come with every dimmi workspace."
        />
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-3 [&>*]:min-w-0">
          {EXTRAS.map((extra) => (
            <div
              key={extra.title}
              className="flex flex-col gap-5 overflow-hidden rounded-xl border border-separator-border bg-background-full"
            >
              <div className="flex flex-col gap-2 px-6 pt-6">
                <h3 className="text-[17px] leading-6 font-medium text-text-primary">{extra.title}</h3>
                <p className="text-[15px] leading-6 text-pretty text-text-secondary">{extra.body}</p>
              </div>
              <Panel className="mx-6 mb-6 h-60 px-4 pt-4">
                <ProductShot name={extra.shot} alt={extra.alt} bleed />
              </Panel>
            </div>
          ))}
        </div>
        <div className="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-separator-border bg-background-secondary-default/40 px-6 py-5">
          <div className="flex flex-col gap-1">
            <p className="text-[15px] font-medium text-text-primary">Rather keep it on your own server?</p>
            <p className="text-[14px] leading-6 text-text-secondary">
              The self-hosted build runs the same MIT code, with every feature, on a server you pay for.
            </p>
          </div>
          <div className="flex flex-wrap gap-3">
            <ButtonLink href={GITHUB_URL} variant="secondary" size="small" leadingIcon={RiGithubFill}>
              Star on GitHub
            </ButtonLink>
            <ButtonLink href="/self-host" size="small" trailingIcon={RiArrowRightLine}>
              How self-hosting works
            </ButtonLink>
          </div>
        </div>
      </Section>

      <Section anchor="migrate" frameClassName="grid grid-cols-1 items-center gap-10 lg:grid-cols-2 [&>*]:min-w-0">
        <div className="flex flex-col gap-5">
          <h2 className="text-[40px] leading-[1.12] font-medium tracking-[-0.025em] text-balance text-text-primary max-sm:text-[30px]">
            Free migration from Intercom, on our cloud or your server.
          </h2>
          <p className="text-[17px] leading-7 text-pretty text-text-secondary">
            Whether you run dimmi Cloud or your own server, we'll help you bring everything over at no cost. Your
            customers won't notice a thing.
          </p>
          <div className="flex flex-wrap gap-3">
            <ButtonLink href="/docs/migrate/intercom" leadingIcon={RiChat3Line} onClick={openMigrationChat}>
              Get help moving
            </ButtonLink>
            <ButtonLink href="/docs/migrate/intercom" variant="secondary">
              Read the migration guide
            </ButtonLink>
          </div>
        </div>
        <ol className="flex flex-col gap-4">
          {MOVE_STEPS.map((step, index) => (
            <li
              key={step.title}
              className="flex items-start gap-4 rounded-xl border border-separator-border bg-background-full p-5"
            >
              <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-accent-500/15 font-mono text-[13px] font-medium text-accent-700 dark:text-accent-300">
                {index + 1}
              </span>
              <div className="flex flex-col gap-1">
                <h3 className="text-[16px] leading-6 font-medium text-text-primary">{step.title}</h3>
                <p className="text-[15px] leading-6 text-pretty text-text-secondary">{step.body}</p>
              </div>
            </li>
          ))}
        </ol>
      </Section>

      <Questions items={QUESTIONS} />
      <FinalCta title="Keep your Intercom history and drop the per-seat bill." />
    </main>
  );
}

function CellText({ cell, own = false }: { cell: Cell; own?: boolean }) {
  return (
    <div className="flex flex-col gap-0.5">
      <span
        className={
          own ? "text-[15px] leading-6 font-medium text-text-primary" : "text-[15px] leading-6 text-text-primary"
        }
      >
        {cell.value}
      </span>
      <span className="text-[13px] leading-5 text-text-tertiary">{cell.note}</span>
    </div>
  );
}
