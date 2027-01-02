/*
 * Everything the monthly plan includes, as a grid of green checks. Each
 * item was checked against the product: "unlimited" is only said of things
 * with no cap. Where another helpdesk charges for it, the note says what.
 * Titles and notes each fit on one line at every width, so keep them short.
 */
import { RiArrowDownSLine, RiCheckboxCircleLine } from "@remixicon/react";
import { useId, useState } from "react";

import { cx } from "@/utils/cx";

import { useCurrency } from "./use-currency";

const PRICES_CHECKED = "2 January 2027";

interface Item {
  title: string;
  note: string;
}

const first: Item[] = [
  { title: "Unlimited teammates", note: "vs Intercom $19 to $132 a seat" },
  { title: "Unlimited AI agents", note: "vs Chatbase $25 each" },
  { title: "Unlimited workflows", note: "vs Intercom $85 a seat" },
  { title: "Unlimited inboxes", note: "vs Help Scout $10 each" },
  { title: "Unlimited help centers", note: "vs Help Scout $20 each" },
  { title: "Unlimited routines", note: "You pay only for the AI used" },
  { title: "Unlimited SLA policies", note: "vs Intercom $132 a seat" },
  { title: "WhatsApp and Instagram", note: "vs Crisp $95" },
  { title: "Single sign-on", note: "vs Front $65 a seat" },
  { title: "No dimmi badge", note: "vs Chatbase $99" },
];

const more: Item[] = [
  { title: "Ticketing", note: "vs Crisp $295" },
  { title: "Unlimited contacts", note: "vs Crisp $45 for 5,000" },
  { title: "Round robin", note: "vs Help Scout $45 a seat" },
  { title: "Multilingual help center", note: "vs Zendesk $115 a seat" },
  { title: "Custom roles", note: "vs Front $105 a seat" },
  { title: "Audit log", note: "vs Freshdesk $89 a seat" },
  { title: "Unlimited series", note: "vs Intercom $99" },
  { title: "Unlimited procedures", note: "Policies your AI agents follow" },
  { title: "Unlimited articles", note: "On your own domain" },
  { title: "Unlimited teams", note: "Each with its own people" },
  { title: "Unlimited audiences", note: "Live groups of your customers" },
  { title: "Unlimited ticket types", note: "With your own fields" },
  { title: "Slack support", note: "Answer in shared channels" },
  { title: "Support email", note: "Sent from your own domain" },
  { title: "Public changelog", note: "On the web and by email" },
  { title: "Feature requests", note: "Customers vote on them" },
  { title: "Customer ratings", note: "In the messenger and by email" },
  { title: "Reports", note: "Every number opens its chats" },
  { title: "Office hours", note: "Set for each inbox" },
  { title: "Linear, Jira, and GitHub", note: "Linked to your tickets" },
  { title: "API and webhooks", note: "No extra fee" },
  { title: "MCP server", note: "vs Freshdesk $15 per 1,000 uses" },
  { title: "IP allowlist", note: "For the dashboard and the API" },
  { title: "Import from Intercom", note: "Bring your history with you" },
];

function Check({ title, note }: Item) {
  return (
    <li className="flex items-start gap-2.5 bg-background-full p-5 whitespace-nowrap max-sm:px-4 max-sm:py-3.5">
      <RiCheckboxCircleLine className="mt-0.5 size-5 shrink-0 text-accent-600 dark:text-accent-400" aria-hidden />
      <span className="flex min-w-0 flex-col gap-0.5">
        <span className="text-[15px] leading-6 font-medium text-text-primary">{title}</span>
        <span className="text-[13px] leading-5 text-text-secondary">{note}</span>
      </span>
    </li>
  );
}

export function Included() {
  const { prices, format } = useCurrency();
  const [open, setOpen] = useState(false);
  const list = useId();
  const items = [
    { title: `${prices.included} conversations`, note: "Every month, AI and human" },
    { title: `${prices.videos} tutorial videos a month`, note: "Made by AI, with a voice" },
    ...first,
  ];

  return (
    <div className="relative flex flex-col items-center gap-6 px-5 pb-16 sm:px-12">
      <h2 className="text-[16px] leading-7 font-medium text-text-primary">
        Everything in your {format(prices.monthlyFee)}. Free to start, no card.
      </h2>
      <ul
        id={list}
        className="grid w-full grid-cols-1 gap-px overflow-hidden border border-border-button-default bg-separator-border sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4"
      >
        {[...items, ...(open ? more : [])].map((item) => (
          <Check key={item.title} {...item} />
        ))}
      </ul>
      <button
        type="button"
        aria-expanded={open}
        aria-controls={list}
        onClick={() => setOpen(!open)}
        className="inline-flex cursor-pointer items-center gap-1.5 rounded-lg border border-border-button-default bg-background-full px-4 py-2 text-[14px] leading-5 font-medium text-text-primary outline-none transition-colors hover:bg-background-secondary-default focus-visible:ring-2 focus-visible:ring-border-focus-ring"
      >
        {open ? "See less" : `See ${more.length} more`}
        <RiArrowDownSLine className={cx("size-4 transition-transform", open && "rotate-180")} aria-hidden />
      </button>
      <p className="text-center text-[12px] leading-5 text-pretty text-text-tertiary">
        Other companies' prices are per month, for the cheapest plan or add-on that has it, billed yearly where they
        offer it. Checked {PRICES_CHECKED}.
      </p>
    </div>
  );
}
