/*
 * The layout every /vs page shares: a centered hero over the real inbox, a
 * row-by-row table, a cost section, what dimmi adds, an optional move
 * across, and the questions a buyer asks. Each page brings its own words;
 * only the frame is shared, so no two pages read alike.
 */
import { RiArrowRightLine, RiChat3Line, RiCheckLine, RiGithubFill } from "@remixicon/react";
import type { MouseEvent, ReactNode } from "react";

import { ButtonLink } from "@/components/base/buttons/button";

import { Intro, MonoLink, Panel, Section, Tag } from "../components/container";
import { Questions } from "../components/product-page";
import { ProductShot } from "../components/product-shot";
import { APP_URL, GITHUB_URL } from "../links";
import { FinalCta } from "../sections/final-cta";
import type { SHOTS } from "../shots";

export type VsCell = { value: string; note: string };
export type VsRow = { label: string; dimmi: VsCell; rival: VsCell };
export type VsExtra = { title: string; body: string; shot: keyof typeof SHOTS; alt: string };
export type VsStep = { title: string; body: string };

export type VsPageProps = {
  rival: string;
  title: string;
  lede: ReactNode;
  checks: string[];
  table: { title: string; body: string; rows: VsRow[]; source: string };
  /* Left out where the rival's prices don't compare fairly per seat or conversation. */
  cost?: { title: string; body: string; chart: ReactNode };
  extras: { title: string; body: string; items: VsExtra[] };
  /* The self-host strip under the extras, in each page's own words. */
  selfHost: { title: string; body: string };
  move?: { title: string; body: string; ask: string; steps: VsStep[]; guide?: string };
  questions: { question: string; answer: string }[];
  /* The other comparisons this page points to, so they link to each other. */
  related: { href: string; rival: string }[];
  closing: string;
};

export function VsPage(props: VsPageProps) {
  const { rival, title, lede, checks, table, cost, extras, selfHost, move, questions, related, closing } = props;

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
              <a href="/vs" className="transition-colors hover:text-text-primary">
                Compare
              </a>
              <span aria-hidden>/</span>
              <span className="text-text-secondary" aria-current="page">
                dimmi vs {rival}
              </span>
            </nav>
            <Tag className="self-center">dimmi vs {rival}</Tag>
            <h1 className="max-w-3xl text-[60px] leading-[1.04] font-medium tracking-[-0.035em] text-balance text-text-primary max-md:text-[46px] max-sm:text-[36px]">
              {title}
            </h1>
            <p className="max-w-2xl text-[18px] leading-7 text-pretty text-text-secondary">{lede}</p>
            <div className="mt-2 flex flex-wrap justify-center gap-3">
              <ButtonLink href={`${APP_URL}/signup`} trailingIcon={RiArrowRightLine}>
                Start free, no card
              </ButtonLink>
              {move ? (
                <ButtonLink href="#move" variant="secondary">
                  How the move works
                </ButtonLink>
              ) : (
                <ButtonLink href="/self-host" variant="secondary">
                  Self-host it
                </ButtonLink>
              )}
            </div>
            <ul className="mt-1 flex flex-wrap justify-center gap-x-6 gap-y-2 text-[15px] leading-6 text-text-primary">
              {checks.map((item) => (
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
        <Intro title={table.title} body={table.body} />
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
                <th className="px-5 py-4 text-[15px] font-medium text-text-secondary">{rival}</th>
              </tr>
            </thead>
            <tbody>
              {table.rows.map((row) => (
                <tr key={row.label} className="border-b border-separator-border last:border-b-0">
                  <th scope="row" className="px-5 py-4 align-top text-[14px] leading-6 font-medium text-text-secondary">
                    {row.label}
                  </th>
                  <td className="bg-background-secondary-default/60 px-5 py-4 align-top">
                    <CellText cell={row.dimmi} own />
                  </td>
                  <td className="px-5 py-4 align-top">
                    <CellText cell={row.rival} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <p className="text-[13px] leading-5 text-text-tertiary">{table.source}</p>
      </Section>

      {cost ? (
        <Section frameClassName="flex flex-col gap-12">
          <Intro title={cost.title} body={cost.body} />
          <div className="mx-auto w-full max-w-4xl">{cost.chart}</div>
          <div className="flex flex-wrap items-center justify-center gap-6">
            <MonoLink href="/pricing">See the full price book</MonoLink>
          </div>
        </Section>
      ) : null}

      <Section frameClassName="flex flex-col gap-12">
        <Intro title={extras.title} body={extras.body} />
        <div className="grid grid-cols-1 gap-6 lg:grid-cols-3 [&>*]:min-w-0">
          {extras.items.map((extra) => (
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
            <p className="text-[15px] font-medium text-text-primary">{selfHost.title}</p>
            <p className="text-[14px] leading-6 text-text-secondary">{selfHost.body}</p>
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

      {move ? <Move {...move} /> : null}

      <Questions items={questions} />
      <Section frameClassName="flex flex-wrap items-center gap-x-6 gap-y-3">
        <span className="text-[14px] leading-6 text-text-secondary">Weighing up something else?</span>
        {related.map((item) => (
          <MonoLink key={item.href} href={item.href}>
            dimmi vs {item.rival}
          </MonoLink>
        ))}
        <MonoLink href="/vs">All comparisons</MonoLink>
      </Section>
      <FinalCta title={closing} />
    </main>
  );
}

function Move({ title, body, ask, steps, guide }: NonNullable<VsPageProps["move"]>) {
  /*
   * Opens dimmi's own messenger with the ask already sent, so the agent
   * picks it up. Where no messenger loads (local builds, staging), the
   * link goes to the guide, or the docs, instead.
   */
  const openChat = (event: MouseEvent) => {
    const messenger = (window as unknown as { Dimmi?: (name: string, ...args: unknown[]) => void }).Dimmi;
    if (messenger) {
      event.preventDefault();
      messenger("ask", ask);
    }
  };

  return (
    <Section anchor="move" frameClassName="grid grid-cols-1 items-center gap-10 lg:grid-cols-2 [&>*]:min-w-0">
      <div className="flex flex-col gap-5">
        <h2 className="text-[40px] leading-[1.12] font-medium tracking-[-0.025em] text-balance text-text-primary max-sm:text-[30px]">
          {title}
        </h2>
        <p className="text-[17px] leading-7 text-pretty text-text-secondary">{body}</p>
        <div className="flex flex-wrap gap-3">
          <ButtonLink href={guide ?? "/docs"} leadingIcon={RiChat3Line} onClick={openChat}>
            Get help moving
          </ButtonLink>
          {guide ? (
            <ButtonLink href={guide} variant="secondary">
              Read the migration guide
            </ButtonLink>
          ) : null}
        </div>
      </div>
      <ol className="flex flex-col gap-4">
        {steps.map((step, index) => (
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
  );
}

function CellText({ cell, own = false }: { cell: VsCell; own?: boolean }) {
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
