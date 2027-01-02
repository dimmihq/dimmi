import { RiCheckLine, RiServerLine } from "@remixicon/react";

import { cx } from "@/utils/cx";

import { Intro, MonoLink, Section, Tag } from "../components/container";
import { GitHubStars } from "../components/github-stars";
import { Questions } from "../components/product-page";
import { GITHUB_URL } from "../links";
import { PriceSteps } from "../pricing/book";
import { Calculator } from "../pricing/calculator";
import { CompareBars } from "../pricing/comparison";
import { CHECKED_ON, COMPETITORS, competitorBill, RESOLUTION_RATE, SCENARIOS } from "../pricing/competitors";
import { CurrencyProvider, CurrencySwitch } from "../pricing/currency";
import { bill, dollars } from "../pricing/prices";
import { SERVERS } from "../pricing/servers";
import { useCurrency } from "../pricing/use-currency";
import { FinalCta } from "../sections/final-cta";
import { track } from "../track";

const mono = "font-mono text-[12px] leading-5 font-medium tracking-[0.04em] uppercase";

function Hero() {
  const { prices, format } = useCurrency();
  return (
    <section className="relative bg-background-full">
      <div className="relative mx-auto w-full max-w-[1200px] overflow-hidden border-x border-separator-border">
        <div
          aria-hidden
          className="pointer-events-none absolute inset-0 opacity-60 [background-image:linear-gradient(var(--color-separator-border)_1px,transparent_1px),linear-gradient(90deg,var(--color-separator-border)_1px,transparent_1px)] [background-size:64px_64px] [mask-image:radial-gradient(60%_50%_at_50%_30%,black,transparent)]"
        />
        <div className="relative flex flex-col items-center gap-6 px-5 pt-20 pb-16 text-center sm:px-12 md:pt-28">
          <Tag className="self-center">Pricing</Tag>
          <h1 className="max-w-3xl text-[60px] leading-[1.04] font-medium tracking-[-0.035em] text-balance text-text-primary max-md:text-[46px] max-sm:text-[36px]">
            {format(prices.monthlyFee)} a month for your whole team.
          </h1>
          <p className="max-w-[560px] text-[18px] leading-8 text-pretty text-text-secondary max-sm:text-[16px] max-sm:leading-7">
            The plan covers {prices.included} customer conversations a month, whether the AI or your team answers. Past
            that, you pay per conversation, and the price drops as you grow.
          </p>
          <ul className="mt-1 flex flex-wrap justify-center gap-x-6 gap-y-2 text-[15px] leading-6 text-text-primary">
            {[`${prices.included} conversations`, "Unlimited seats", "AI included", "Free to start, no card"].map(
              (item) => (
                <li key={item} className="inline-flex items-center gap-1.5">
                  <RiCheckLine className="size-4 text-accent-600 dark:text-accent-400" aria-hidden />
                  {item}
                </li>
              ),
            )}
          </ul>
        </div>
        <div className="relative flex flex-col gap-6 border-t border-separator-border px-5 py-12 sm:px-12 md:py-16">
          <div className="flex flex-wrap items-center justify-between gap-3">
            <span className="text-[14px] leading-5 text-text-secondary">
              Naira has its own prices, set for teams in Nigeria.
            </span>
            <CurrencySwitch />
          </div>
          <Calculator />
        </div>
      </div>
    </section>
  );
}

/*
 * A busy month next to one with 60% less support. Past the small monthly
 * plan, dimmi's bill follows the volume; Intercom's seat fees charge both months the same, and only
 * its AI resolutions shrink.
 */
function QuietMonths() {
  const { currency, prices, format, fromDollars } = useCurrency();
  const busy = 2000;
  const quiet = Math.round(busy * 0.4);
  const seats = 4;
  const month = (conversations: number) => ({ conversations, aiShare: 0.8, operator: 0, ownModel: false, seats });
  const intercom = COMPETITORS.find((c) => c.name === "Intercom");
  const seatFee = fromDollars(seats * (intercom?.seat?.(seats) ?? 0));
  const theirs = (conversations: number) =>
    intercom ? fromDollars(competitorBill(intercom, month(conversations))) : 0;
  const months = [
    `Busy month, ${busy.toLocaleString("en-US")} conversations`,
    `Quiet month, ${quiet.toLocaleString("en-US")} conversations`,
  ];
  const columns = [
    {
      name: "dimmi",
      note: `${format(prices.monthlyFee)} covers your first ${prices.included} conversations. The rest of the bill follows your volume.`,
      totals: [bill(month(busy), currency).total, bill(month(quiet), currency).total],
      fixed: prices.monthlyFee,
      own: true,
    },
    {
      name: `Intercom, ${seats} seats`,
      note: `${format(seatFee)} of seats every month, busy or not. Only the AI resolutions on top shrink.`,
      totals: [theirs(busy), theirs(quiet)],
      fixed: seatFee,
      own: false,
    },
  ];
  const highest = Math.max(...columns.flatMap((column) => column.totals));
  return (
    <Section frameClassName="flex flex-col gap-12">
      <Intro
        title="A quiet month costs less."
        body="When support drops 60%, your dimmi bill drops with it. Seat fees charge the same for a dead month as for launch week."
      />
      <div className="grid grid-cols-1 gap-px overflow-hidden border border-border-button-default bg-separator-border lg:grid-cols-2 [&>*]:min-w-0">
        {columns.map((column) => (
          <div key={column.name} className="flex flex-col gap-6 bg-background-full p-7">
            <div className="flex flex-col gap-1">
              <span className="text-[18px] leading-7 font-medium tracking-[-0.015em] text-text-primary">
                {column.name}
              </span>
              <span className="text-[14px] leading-5 text-text-secondary">{column.note}</span>
            </div>
            <ul className="flex flex-col gap-4">
              {column.totals.map((total, i) => (
                <li key={months[i]} className="flex flex-col gap-2">
                  <div className="flex items-baseline justify-between gap-4 text-[14px] leading-5">
                    <span className="text-text-secondary">{months[i]}</span>
                    <span
                      className={
                        column.own ? "font-medium text-text-primary tabular-nums" : "text-text-secondary tabular-nums"
                      }
                    >
                      {format(Math.round(total))}
                    </span>
                  </div>
                  <MonthBar total={total} fixed={column.fixed} highest={highest} own={column.own} />
                </li>
              ))}
            </ul>
          </div>
        ))}
      </div>
    </Section>
  );
}

/* One month as a bar: the part that never changes, then the part that follows the volume. */
function MonthBar({ total, fixed, highest, own }: { total: number; fixed: number; highest: number; own: boolean }) {
  return (
    <span className="flex h-3 overflow-hidden rounded-full bg-background-secondary-default">
      <span
        title={own ? "Monthly plan" : "Seats"}
        className={cx("block h-full", own ? "bg-accent-700 dark:bg-accent-300" : "bg-foreground-icon-tertiary")}
        style={{ width: `${(fixed / highest) * 100}%` }}
      />
      <span
        className={cx("block h-full rounded-e-full", own ? "bg-accent-500" : "bg-foreground-icon-tertiary/40")}
        style={{ width: `${((total - fixed) / highest) * 100}%` }}
      />
    </span>
  );
}

/*
 * What the monthly plan covers and what is billed on top of it, side by
 * side, so nothing on the first bill is a surprise.
 */
function ThePlan() {
  const { prices, format, unit } = useCurrency();
  const [first] = prices.bands;
  const columns = [
    {
      title: `In the ${format(prices.monthlyFee)} plan`,
      rows: [
        ["Conversations", `${prices.included} a month, AI or human`],
        ["Teammates", "unlimited"],
        ["Channels, workflows, and reports", "included"],
        ["Help center and changelogs", "included"],
      ],
    },
    {
      title: "Billed by use, only if you use it",
      rows: [
        ["Extra AI conversations", `${unit(first.ai)}, then less`],
        ["Extra human conversations", `${unit(first.human)}, then less`],
        ["Operator runs", `about ${unit(prices.typicalRun)} each`],
        ["Broadcast and series emails", `${format(prices.emailPerThousand)} per 1,000`],
        ["AI voice calls and narrated videos", "by length"],
      ],
    },
  ];
  return (
    <Section frameClassName="flex flex-col gap-12">
      <Intro
        title="What does the plan cover?"
        body={`Start free with ${prices.free} conversations or ${prices.freeDays} days, whichever ends first. Then add a card and the plan begins.`}
      />
      <div className="grid grid-cols-1 gap-px overflow-hidden border border-border-button-default bg-separator-border lg:grid-cols-2 [&>*]:min-w-0">
        {columns.map((column) => (
          <div key={column.title} className="flex flex-col gap-4 bg-background-full p-7">
            <h3 className="text-[18px] leading-7 font-medium tracking-[-0.015em] text-text-primary">{column.title}</h3>
            <dl className="flex flex-col divide-y divide-separator-border border-t border-separator-border text-[15px] leading-6">
              {column.rows.map(([label, value]) => (
                <div key={label} className="flex justify-between gap-4 py-3">
                  <dt className="text-text-secondary">{label}</dt>
                  <dd className="shrink-0 text-end text-text-primary tabular-nums">{value}</dd>
                </div>
              ))}
            </dl>
          </div>
        ))}
      </div>
    </Section>
  );
}

function WhatCounts() {
  const { prices, unit } = useCurrency();
  const rules = [
    { title: "One thread, one charge", body: "A conversation counts once until it stays quiet for 7 days." },
    { title: "AI or human rate", body: "It counts as AI if the dimmi agent replies at least once." },
    {
      title: "Long AI threads",
      body: `The AI keeps answering. Every 10 replies or ${unit(prices.aiCostPerConversation)} of AI use counts as one more, whichever adds up to more.`,
    },
    { title: "Messages you send first", body: "Outbound messages stay free until the customer replies." },
  ];
  return (
    <Section frameClassName="flex flex-col gap-12">
      <Intro
        title="What counts as a conversation?"
        body="The same 4 rules apply to the conversations in your plan and the ones past it."
      />
      <dl className="grid grid-cols-1 gap-px overflow-hidden border border-border-button-default bg-separator-border sm:grid-cols-2 [&>*]:min-w-0">
        {rules.map((rule, i) => (
          <div key={rule.title} className="flex flex-col gap-2 bg-background-full p-7">
            <span className={`text-text-tertiary ${mono}`}>{String(i + 1).padStart(2, "0")}</span>
            <dt className="text-[18px] leading-7 font-medium tracking-[-0.015em] text-text-primary">{rule.title}</dt>
            <dd className="text-[15px] leading-6 text-text-secondary">{rule.body}</dd>
          </div>
        ))}
      </dl>
    </Section>
  );
}

function PriceBook() {
  const { prices, format } = useCurrency();
  return (
    <Section frameClassName="grid grid-cols-1 gap-12 lg:grid-cols-[0.8fr_1.2fr] [&>*]:min-w-0">
      <div className="flex flex-col gap-4">
        <h2 className="text-[40px] leading-[1.12] font-medium tracking-[-0.025em] text-text-primary max-sm:text-[30px]">
          The price book.
        </h2>
        <p className="max-w-[340px] text-[16px] leading-7 text-text-secondary">
          Like tax brackets, except the rate goes down as you grow. Past 10,000 a month, we agree a price with you.
        </p>
        <p className="max-w-[340px] text-[16px] leading-7 text-text-secondary">
          Your {prices.included} included conversations come back every month. AI conversations use them first, because
          those cost more.
        </p>
      </div>
      <div className="flex flex-col gap-8">
        <PriceSteps />
        <dl className="grid grid-cols-1 gap-x-8 gap-y-4 sm:grid-cols-3">
          {[
            { label: "Seats", value: "included, unlimited" },
            { label: "Help center & changelogs", value: "included" },
            { label: "Broadcast & series emails", value: `${format(prices.emailPerThousand)} per 1,000` },
          ].map((item) => (
            <div key={item.label} className="flex flex-col justify-between gap-0.5">
              <dt className="text-[14px] leading-5 text-text-secondary">{item.label}</dt>
              <dd className="text-[16px] leading-7 text-text-primary">{item.value}</dd>
            </div>
          ))}
        </dl>
      </div>
    </Section>
  );
}

/*
 * Operator runs, priced from what each one cost. The figures
 * come from the price book, so they move with it.
 */
function AiCredits() {
  const { prices, format, unit } = useCurrency();
  const ways = [
    {
      title: "Pay for what each run uses",
      body: `Each Operator thread, routine, and simulation test spends credits. A typical run costs ${unit(prices.typicalRun * 0.6)} to ${unit(prices.typicalRun)}.`,
    },
    {
      title: `${format(prices.freeCredits)} free, once`,
      body: `That covers about ${Math.round((prices.freeCredits * 100) / prices.typicalRun)} Operator runs. Past it, we ask for a card and bill each run at the same rate.`,
    },
    {
      title: `${format(0)} on your own key`,
      body: "Connect Anthropic, OpenAI, or your ChatGPT plan. Your provider bills the tokens, and we charge nothing.",
    },
  ];
  return (
    <Section frameClassName="flex flex-col gap-12">
      <Intro
        title="Operator runs spend AI credits."
        body="An Operator run is a thread, a routine, or a simulation test. One answers a quick question. Another reads 40 conversations and drafts a workflow. A flat price would overcharge the first or lose money on the second, so you pay for what each run used."
      />
      <dl className="grid grid-cols-1 gap-px overflow-hidden border border-border-button-default bg-separator-border lg:grid-cols-3 [&>*]:min-w-0">
        {ways.map((way) => (
          <div key={way.title} className="flex flex-col gap-2 bg-background-full p-7">
            <dt className="text-[18px] leading-7 font-medium tracking-[-0.015em] text-text-primary tabular-nums">
              {way.title}
            </dt>
            <dd className="text-[15px] leading-6 text-pretty text-text-secondary">{way.body}</dd>
          </div>
        ))}
      </dl>
      <p className="mx-auto max-w-[560px] text-center text-[14px] leading-6 text-text-tertiary">
        Your monthly spend cap covers credits too. When you hit it, Operator pauses and your AI agent keeps answering
        customers.
      </p>
    </Section>
  );
}

/*
 * The three biggest ways to shrink a dimmi bill, in one place. The figures are
 * worked out from the price book, so they move with it.
 */
function LessMoney() {
  const { currency, format } = useCurrency();
  const example = 5000;
  const included = bill({ conversations: example, aiShare: 1, operator: 0, ownModel: false }, currency).total;
  const own = bill({ conversations: example, aiShare: 1, operator: 0, ownModel: true }, currency).total;
  const ways = [
    {
      title: "Bring your own model keys",
      body: "Use Anthropic, OpenAI, or your ChatGPT plan, and AI conversations drop to the human rate.",
      note: `${example.toLocaleString("en-US")} AI chats: ${format(own)}, not ${format(included)}`,
    },
    {
      title: "Skip Operator, use MCP",
      body: `Operator spends AI credits. Connect the assistant you already pay for over MCP for ${format(0)}.`,
      note: `MCP calls: ${format(0)}`,
    },
    {
      title: "Self-host it",
      body: "Same full code under MIT on your own server. We get a GitHub star if you feel generous.",
      note: `Paid to dimmi: ${format(0)}`,
      link: { href: "#self-host", label: "See what a server costs" },
      githubStars: true,
    },
  ];
  return (
    <Section frameClassName="flex flex-col gap-12">
      <Intro title="How to give us even less money." body="Most pricing pages hide this part." />
      <ol className="grid grid-cols-1 gap-px overflow-hidden rounded-xl border border-border-button-default bg-separator-border lg:grid-cols-3">
        {ways.map((way, i) => (
          <li key={way.title} className="flex flex-col gap-3 bg-background-full p-7">
            <span className={`text-text-tertiary ${mono}`}>{String(i + 1).padStart(2, "0")}</span>
            <h3 className="text-[20px] leading-7 font-medium tracking-[-0.02em] text-text-primary">{way.title}</h3>
            <p className="text-[15px] leading-6 text-pretty text-text-secondary">{way.body}</p>
            <span className="mt-auto flex flex-col gap-2 pt-3">
              <span className="text-[14px] leading-5 font-medium text-accent-700 tabular-nums dark:text-accent-300">
                {way.note}
              </span>
              {way.link ? <MonoLink href={way.link.href}>{way.link.label}</MonoLink> : null}
              {way.githubStars ? <GitHubStars location="pricing" size="small" className="mt-1 self-start" /> : null}
            </span>
          </li>
        ))}
      </ol>
    </Section>
  );
}

function Comparison() {
  return (
    <Section frameClassName="flex flex-col gap-10">
      <Intro
        title="What the same support costs elsewhere."
        body="They're good products. Most charge per seat, and all of them gate features behind bigger plans."
      />
      <CompareBars />
      <p className="max-w-[760px] text-[14px] leading-6 text-text-tertiary">
        Each vendor's cheapest plan with an AI agent, at its published price, checked {CHECKED_ON}:{" "}
        {COMPETITORS.map((c, i) => (
          <span key={c.name}>
            <a href={c.source} title={c.basis} className="underline underline-offset-4 hover:text-text-secondary">
              {c.name}
            </a>
            {i < COMPETITORS.length - 1 ? ", " : ". "}
          </span>
        ))}
        The AI answers {Math.round(SCENARIOS[0].aiShare * 100)}% of conversations and theirs resolves{" "}
        {Math.round(RESOLUTION_RATE * 100)}% of those. Intercom is at its yearly price for new customers, $19 a seat
        instead of $29. Up to 10 seats, Crisp is on Essentials, which has no ticketing. Side-by-side:{" "}
        <a href="/vs/intercom" className="underline underline-offset-4 hover:text-text-secondary">
          Intercom
        </a>
        ,{" "}
        <a href="/vs/chatwoot" className="underline underline-offset-4 hover:text-text-secondary">
          Chatwoot
        </a>
        ,{" "}
        <a href="/vs/zendesk" className="underline underline-offset-4 hover:text-text-secondary">
          Zendesk
        </a>
        ,{" "}
        <a href="/vs/help-scout" className="underline underline-offset-4 hover:text-text-secondary">
          Help Scout
        </a>
        ,{" "}
        <a href="/vs/crisp" className="underline underline-offset-4 hover:text-text-secondary">
          Crisp
        </a>
        ,{" "}
        <a href="/vs/tawk-to" className="underline underline-offset-4 hover:text-text-secondary">
          tawk.to
        </a>
        ,{" "}
        <a href="/vs/front" className="underline underline-offset-4 hover:text-text-secondary">
          Front
        </a>
        ,{" "}
        <a href="/vs/freshdesk" className="underline underline-offset-4 hover:text-text-secondary">
          Freshdesk
        </a>
        , or{" "}
        <a href="/vs" className="underline underline-offset-4 hover:text-text-secondary">
          all comparisons
        </a>
        .
      </p>
    </Section>
  );
}

function SelfHost() {
  return (
    <Section anchor="self-host" frameClassName="flex flex-col gap-12">
      <div className="grid grid-cols-1 gap-x-16 gap-y-6 lg:grid-cols-[1fr_minmax(0,460px)] [&>*]:min-w-0">
        <div className="flex flex-col gap-4">
          <Tag>Self-host</Tag>
          <h2 className="max-w-[560px] text-[40px] leading-[1.12] font-medium tracking-[-0.025em] text-balance text-text-primary max-sm:text-[30px]">
            Run it yourself. We take nothing.
          </h2>
        </div>
        <div className="flex flex-col gap-4 lg:pt-11">
          <p className="text-[16px] leading-7 text-pretty text-text-primary">
            You pay your server, your AI provider, and your email provider. We are not in that sentence.
          </p>
          <MonoLink href={GITHUB_URL} onClick={() => track("github_click", { location: "pricing" })}>
            Install from GitHub
          </MonoLink>
        </div>
      </div>
      <div className="grid grid-cols-1 gap-6 md:grid-cols-3 [&>*]:min-w-0">
        {SERVERS.map((server) => (
          <div
            key={server.name}
            className="flex flex-col gap-5 rounded-xl border border-border-button-default bg-background-full p-7"
          >
            <div className="flex items-center justify-between gap-3">
              <span className={`text-text-tertiary ${mono}`}>{server.name}</span>
              <RiServerLine className="size-5 text-foreground-icon-tertiary" aria-hidden />
            </div>
            <div className="flex flex-col gap-1">
              <span className="text-[30px] leading-9 font-medium tracking-[-0.02em] text-text-primary tabular-nums">
                {server.price}
                <span className="text-[16px] font-normal text-text-secondary"> a month</span>
              </span>
              <span className="text-[14px] leading-5 text-text-secondary">{server.where}</span>
            </div>
            <dl className="flex flex-col divide-y divide-separator-border border-y border-separator-border text-[15px] leading-6">
              {server.specs.map(([label, value]) => (
                <div key={label} className="flex justify-between gap-4 py-2">
                  <dt className="text-text-secondary">{label}</dt>
                  <dd className="text-end text-text-primary">{value}</dd>
                </div>
              ))}
            </dl>
          </div>
        ))}
      </div>
    </Section>
  );
}

function questionsIn(prices: ReturnType<typeof useCurrency>["prices"], format: (value: number) => string) {
  return [
    {
      question: "Then how do you make money?",
      answer:
        "From the monthly plan, extra conversations, and AI credits on dimmi Cloud. If you self-host, you pay us nothing and we're fine with it.",
    },
    {
      question: "Can my bill surprise me?",
      answer: "Not if you set a spend cap. It covers AI credits too, and we alert you before you reach it.",
    },
    {
      question: "When do you charge my card?",
      answer: `On the 1st of each month: ${format(prices.monthlyFee)} for the month ahead, plus anything you used past the plan in the month before. Your first plan charge covers only the days left in that month.`,
    },
    {
      question: "Do unused conversations roll over?",
      answer: `No. You get ${prices.included} on the 1st of each month, and whatever is left ends with the month.`,
    },
    {
      question: "Why isn't an Operator run a flat price, like a conversation?",
      answer: `A customer conversation costs us about the same every time. An Operator run costs whatever its work takes: one quick answer, or an afternoon of reading your workspace. Credits charge each run for what it used, and your first ${format(prices.freeCredits)} is on us.`,
    },
    {
      question: "Is dimmi ever the more expensive one?",
      answer: `Sometimes, on paper. Two people answering 2,000 conversations by hand pay ${dollars(bill({ conversations: 2000, aiShare: 0, operator: 0, ownModel: false }).total)} on dimmi and $38 on the cheapest entry plan. That plan has no custom reports or multiple SLA policies. On plans with those, they pay $90 or more.`,
    },
    {
      question: "Do WhatsApp, SMS, and phone calls cost extra?",
      answer:
        "You connect your own carrier account, and they bill you for messages and minutes. If your AI agent talks on a call, we add its voice at about 2¢ a minute.",
    },
    {
      question: "When do I need a card?",
      answer: `After your first ${prices.free} conversations or ${prices.freeDays} days, before your first email broadcast, or once your free ${format(prices.freeCredits)} of AI credits runs out.`,
    },
    {
      question: "What happens when my free start ends and I have no card?",
      answer:
        "Your AI agent stops and your dashboard asks for a card. Customers can still write to you, and their messages are waiting in your inbox once you add one.",
    },
  ];
}

function PricingQuestions() {
  const { prices, format } = useCurrency();
  return <Questions items={questionsIn(prices, format)} />;
}

export function PricingPage() {
  return (
    <CurrencyProvider>
      <Hero />
      <ThePlan />
      <QuietMonths />
      <WhatCounts />
      <PriceBook />
      <AiCredits />
      <LessMoney />
      <Comparison />
      <SelfHost />
      <PricingQuestions />
      <FinalCta />
    </CurrencyProvider>
  );
}
