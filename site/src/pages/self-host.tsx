import {
  RiArrowRightLine,
  RiCheckLine,
  RiFileCopyLine,
  RiGithubFill,
  RiServerLine,
  RiShieldCheckLine,
  RiTerminalBoxLine,
} from "@remixicon/react";
import { useState } from "react";

import { ButtonLink } from "@/components/base/buttons/button";
import { cx } from "@/utils/cx";

import { Code } from "../components/code";
import { Intro, MonoLink, Panel, Section, Tag } from "../components/container";
import { Questions } from "../components/product-page";
import { ProductShot } from "../components/product-shot";
import { APP_URL, GITHUB_URL } from "../links";
import { FREE_CONVERSATIONS, MONTHLY_FEE } from "../pricing/prices";
import { SERVERS } from "../pricing/servers";
import { TerminalScene } from "../scenes/terminal-scene";
import { SDK_COUNT } from "../sdks";
import { FinalCta } from "../sections/final-cta";

const INSTALL_COMMAND = `curl -fsSL https://github.com/dimmihq/dimmi/releases/latest/download/install.sh \\
  | bash -s -- --domain support.example.com --email ops@example.com`;

const CLOUD_VS_SELF_HOST = [
  { area: "Who runs the server", selfHosted: "You", cloud: "We do" },
  {
    area: "What you pay dimmi",
    selfHosted: "$0",
    cloud: `$${MONTHLY_FEE} a month after ${FREE_CONVERSATIONS} free conversations`,
  },
  { area: "Features", selfHosted: "Every one, SSO included", cloud: "Every one, SSO included" },
  { area: "Email, Slack, and Meta", selfHosted: "Your own app credentials", cloud: "Ready to connect" },
  { area: "AI models", selfHosted: "Your own API keys", cloud: "Ours, or your own keys" },
  { area: "Upgrades", selfHosted: "dimmictl upgrade", cloud: "We ship them" },
  { area: "Audit log history", selfHosted: "Kept forever", cloud: "Kept 365 days" },
] as const;

const QUESTIONS = [
  {
    question: "What hardware do I need to self-host dimmi?",
    answer:
      "Ubuntu or Debian with 1 vCPU, 1 GB of RAM, and 1 GB of swap runs a small team. Pick 2 vCPU and 4 GB if you want malware scanning on attachments. That's about $7 a month at Hetzner.",
  },
  {
    question: "How do upgrades and backups work?",
    answer:
      "The installer adds dimmictl to your server. Run dimmictl backup for a Postgres dump, and dimmictl upgrade to pull the newest release and run its migrations.",
  },
  {
    question: "Is any feature held back from the self-hosted edition?",
    answer: `No. Your server runs the same MIT code as dimmi Cloud, so SAML SSO, audit logs, procedures, Operator, workflows, and all ${SDK_COUNT} SDKs come with it. There's no license key to buy.`,
  },
  {
    question: "Can I run dimmi on Kubernetes?",
    answer:
      "You can. Run the ghcr.io/dimmihq/dimmi image next to Postgres and Valkey, and point your probes at /up. We don't publish a Helm chart yet, so the installer or Docker Compose is the quicker start.",
  },
  {
    question: "How does AI work on a self-hosted server?",
    answer:
      "Add your OpenAI, Anthropic, or compatible API key in workspace settings. Your server calls the provider directly, and we never see or mark up that usage.",
  },
];

function trackInstallCopy(location: string) {
  const wt = (window as unknown as { webTraffic?: { track?: (name: string, data?: Record<string, string>) => void } })
    .webTraffic;
  wt?.track?.("install_copy", { location });
}

function trackGitHubClick(location: string) {
  const wt = (window as unknown as { webTraffic?: { track?: (name: string, data?: Record<string, string>) => void } })
    .webTraffic;
  wt?.track?.("github_click", { location });
}

function CopyInstallBar() {
  const [copied, setCopied] = useState(false);

  async function copyCommand() {
    try {
      await navigator.clipboard.writeText(INSTALL_COMMAND);
    } catch {
      // Clipboard API may be blocked in non-HTTPS local previews; still record copy intent.
    }
    setCopied(true);
    trackInstallCopy("self-host");
    setTimeout(() => setCopied(false), 2000);
  }

  return (
    <div className="overflow-hidden rounded-xl border border-border-button-default bg-background-full shadow-xs">
      <div className="flex flex-wrap items-center justify-between gap-2 border-b border-separator-border px-4 py-2.5">
        <span className="inline-flex items-center gap-2 font-mono text-[12px] leading-5 font-medium tracking-[0.04em] text-text-tertiary uppercase">
          <RiTerminalBoxLine className="size-4 text-accent-600 dark:text-accent-400" aria-hidden />
          One-line Linux installer
        </span>
        <button
          type="button"
          onClick={copyCommand}
          className="inline-flex items-center gap-1.5 rounded-md border border-border-button-default bg-background-secondary-default px-2.5 py-1 text-[13px] leading-5 font-medium text-text-primary transition-colors hover:bg-background-secondary-hover"
        >
          {copied ? (
            <>
              <RiCheckLine className="size-4 text-accent-600 dark:text-accent-400" aria-hidden />
              Copied
            </>
          ) : (
            <>
              <RiFileCopyLine className="size-4 text-foreground-icon-secondary" aria-hidden />
              Copy command
            </>
          )}
        </button>
      </div>
      <Code code={INSTALL_COMMAND} />
    </div>
  );
}

export function SelfHostPage() {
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
              <span className="text-text-secondary" aria-current="page">
                Self-host
              </span>
            </nav>
            <Tag className="self-center">Self-hosted · MIT</Tag>
            <h1 className="max-w-3xl text-[60px] leading-[1.04] font-medium tracking-[-0.035em] text-balance text-text-primary max-md:text-[46px] max-sm:text-[36px]">
              Self-host dimmi on a $7 server and pay us nothing.
            </h1>
            <p className="max-w-2xl text-[18px] leading-7 text-pretty text-text-secondary">
              The self-hosted build runs the same MIT code as dimmi Cloud. One command sets up the inbox, AI agents,
              help center, and workflows on your server in about 5 minutes.
            </p>
            <div className="mt-2 flex flex-wrap justify-center gap-3">
              <ButtonLink href="/docs/self-hosting/" trailingIcon={RiArrowRightLine}>
                Read self-hosting docs
              </ButtonLink>
              <ButtonLink
                href={GITHUB_URL}
                variant="secondary"
                leadingIcon={RiGithubFill}
                onClick={() => trackGitHubClick("self-host-hero")}
              >
                Star on GitHub
              </ButtonLink>
            </div>
          </div>
          <div className="site-panel relative border-t border-separator-border px-5 py-10 sm:px-12">
            <div className="mx-auto flex max-w-4xl flex-col gap-8">
              <CopyInstallBar />
              <div className="flex justify-center">
                <TerminalScene />
              </div>
            </div>
          </div>
        </div>
      </section>

      <Section frameClassName="flex flex-col gap-12">
        <Intro
          title="What your server costs each month."
          body="You pay your host, and dimmi gets $0. Each size runs dimmi, Postgres, Valkey, and Caddy, which keeps your HTTPS certificate renewed."
        />
        <div className="grid grid-cols-1 gap-6 md:grid-cols-3 [&>*]:min-w-0">
          {SERVERS.map((server, idx) => (
            <div
              key={server.name}
              className={cx(
                "flex flex-col justify-between gap-6 rounded-xl border p-6",
                idx === 1
                  ? "border-accent-500/50 bg-background-secondary-default/50"
                  : "border-separator-border bg-background-full",
              )}
            >
              <div className="flex flex-col gap-3">
                <div className="flex items-center justify-between gap-2">
                  <span className="inline-flex items-center gap-2 font-mono text-[12px] leading-5 font-medium tracking-[0.04em] text-text-tertiary uppercase">
                    <RiServerLine className="size-4 text-accent-600 dark:text-accent-400" aria-hidden />
                    {server.name}
                  </span>
                  {idx === 1 ? (
                    <span className="rounded-full bg-accent-500/15 px-2.5 py-0.5 font-mono text-[11px] font-medium text-accent-700 dark:text-accent-300">
                      Most teams
                    </span>
                  ) : null}
                </div>
                <div className="flex items-baseline gap-2">
                  <span className="text-[36px] leading-none font-medium tracking-[-0.03em] text-text-primary">
                    {server.price}
                  </span>
                  <span className="text-[14px] text-text-tertiary">/ month</span>
                </div>
                <p className="text-[14px] leading-6 text-text-tertiary">{server.where}</p>
                <p className="text-[15px] leading-6 text-pretty text-text-secondary">{server.fits}</p>
              </div>
              <dl className="grid grid-cols-3 gap-3 border-t border-separator-border pt-4">
                {server.specs.map(([label, value]) => (
                  <div key={label} className="flex flex-col gap-0.5">
                    <dt className="font-mono text-[11px] tracking-[0.04em] text-text-tertiary uppercase">{label}</dt>
                    <dd className="text-[14px] font-medium text-text-primary">{value}</dd>
                  </div>
                ))}
              </dl>
            </div>
          ))}
        </div>
        <div className="flex flex-wrap items-center gap-6">
          <MonoLink href="/docs/self-hosting/install/">Full install guide</MonoLink>
          <MonoLink href="/pricing">Compare with dimmi Cloud pricing</MonoLink>
        </div>
      </Section>

      <Section frameClassName="flex flex-col gap-12">
        <Intro
          title="Should you self-host or use dimmi Cloud?"
          body="Both run the same code with every feature. Self-host when you want the data on your own machine, and pick Cloud when you'd rather we ran it."
        />
        <div className="overflow-x-auto rounded-xl border border-separator-border">
          <table className="w-full min-w-[560px] table-fixed border-collapse text-left text-[15px] leading-6">
            <thead>
              <tr className="border-b border-separator-border bg-background-secondary-default/60">
                <th className="px-5 py-3.5 font-mono text-[12px] font-medium tracking-[0.04em] text-text-tertiary uppercase">
                  Area
                </th>
                <th className="px-5 py-3.5 font-mono text-[12px] font-medium tracking-[0.04em] text-accent-700 uppercase dark:text-accent-300">
                  Self-hosted (MIT)
                </th>
                <th className="px-5 py-3.5 font-mono text-[12px] font-medium tracking-[0.04em] text-text-tertiary uppercase">
                  dimmi Cloud
                </th>
              </tr>
            </thead>
            <tbody>
              {CLOUD_VS_SELF_HOST.map((row) => (
                <tr key={row.area} className="border-b border-separator-border last:border-b-0">
                  <th scope="row" className="px-5 py-4 align-top font-medium text-text-primary">
                    {row.area}
                  </th>
                  <td className="px-5 py-4 align-top text-text-secondary">
                    {row.selfHosted === "dimmictl upgrade" ? (
                      <code className="font-mono text-[14px] text-text-primary">{row.selfHosted}</code>
                    ) : (
                      row.selfHosted
                    )}
                  </td>
                  <td className="px-5 py-4 align-top text-text-secondary">{row.cloud}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        <div className="flex flex-wrap items-center gap-6">
          <MonoLink href="/docs/cloud-vs-self-hosted/">Read the full Cloud vs self-hosted breakdown</MonoLink>
          <MonoLink href="/inbox">See the shared inbox</MonoLink>
          <MonoLink href="/agents">See AI support agents</MonoLink>
        </div>
      </Section>

      <Section frameClassName="flex flex-col gap-12">
        <Intro
          title="The exact workspace you get on day one."
          body="Your server boots into the whole product: the shared inbox, agent studio, workflows, tickets, and help center, with nothing kept for a paid edition."
        />
        <Panel className="px-5 pt-10 sm:px-10">
          <ProductShot
            name="inbox"
            alt="dimmi shared inbox showing live customer conversations, details sidebar, and teammate controls"
            bleed
          />
        </Panel>
        <div className="flex flex-wrap items-center justify-between gap-4 rounded-xl border border-separator-border bg-background-secondary-default/40 px-6 py-5">
          <div className="flex items-start gap-3">
            <RiShieldCheckLine className="mt-0.5 size-5 shrink-0 text-accent-600 dark:text-accent-400" aria-hidden />
            <div>
              <p className="text-[15px] font-medium text-text-primary">Read every line before you run it.</p>
              <p className="text-[14px] leading-6 text-text-secondary">
                The Go server, the React dashboard, and the installer are all MIT licensed and public on GitHub.
              </p>
            </div>
          </div>
          <div className="flex flex-wrap gap-3">
            <ButtonLink
              href={GITHUB_URL}
              variant="secondary"
              size="small"
              leadingIcon={RiGithubFill}
              onClick={() => trackGitHubClick("self-host-proof")}
            >
              Star on GitHub
            </ButtonLink>
            <ButtonLink href={`${APP_URL}/signup`} size="small" trailingIcon={RiArrowRightLine}>
              Try dimmi Cloud free
            </ButtonLink>
          </div>
        </div>
      </Section>

      <Questions items={QUESTIONS} />
      <FinalCta />
    </main>
  );
}
