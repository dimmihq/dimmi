/*
 * Everything the monthly plan includes, as a grid of green checks. Each
 * item was checked against the product: "unlimited" is only said of things
 * with no cap. Where another helpdesk charges for it, the note says what.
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
  { title: "Unlimited teammates", note: "Intercom charges $19 to $132 each" },
  { title: "Unlimited AI agents", note: "$25 each at Chatbase" },
  { title: "Unlimited workflows", note: "From $85 a seat at Intercom" },
  { title: "Unlimited inboxes", note: "$10 per extra inbox at Help Scout" },
  { title: "Unlimited help centers", note: "$20 per extra site at Help Scout" },
  { title: "Unlimited routines", note: "Pay only for the AI each run uses" },
  { title: "Unlimited SLA policies", note: "From $132 a seat at Intercom" },
  { title: "WhatsApp and Instagram", note: "From $95 at Crisp" },
  { title: "Single sign-on", note: "From $65 a seat at Front" },
  { title: "No dimmi badge", note: "$99 to remove Chatbase's" },
  { title: "Ticketing", note: "From $295 at Crisp" },
];

const more: Item[] = [
  { title: "Unlimited contacts", note: "Crisp's $45 plan stops at 5,000" },
  { title: "Round robin", note: "From $45 a seat at Help Scout" },
  { title: "Multilingual help center", note: "From $115 a seat at Zendesk" },
  { title: "Custom roles", note: "From $105 a seat at Front" },
  { title: "Audit log", note: "From $89 a seat at Freshdesk" },
  { title: "Unlimited series", note: "$99 at Intercom. We bill only emails" },
  { title: "Unlimited procedures", note: "Policies your AI agents follow" },
  { title: "Unlimited articles", note: "On your own domain" },
  { title: "Unlimited teams", note: "Each with its own people and work" },
  { title: "Unlimited audiences", note: "Live groups of your customers" },
  { title: "Unlimited ticket types", note: "With your own fields and states" },
  { title: "Slack support", note: "Answer customers in shared channels" },
  { title: "Support email", note: "Sent from your own domain" },
  { title: "Public changelog", note: "On the web, in chat, and by email" },
  { title: "Feature requests", note: "Customers vote on what comes next" },
  { title: "Customer ratings", note: "In the messenger and by email" },
  { title: "Reports", note: "Click a number, see the conversations" },
  { title: "Office hours", note: "Set for each inbox" },
  { title: "Linear, Jira, and GitHub", note: "Link tickets to engineering issues" },
  { title: "API and webhooks", note: "No extra fee" },
  { title: "MCP server", note: "$15 per 1,000 actions at Freshdesk" },
  { title: "Your own AI key", note: "Connect your own model provider" },
  { title: "IP allowlist", note: "For the dashboard and the API" },
  { title: "Import from Intercom", note: "Bring your history with you" },
];

function Check({ title, note }: Item) {
  return (
    <li className="flex items-start gap-2.5 bg-background-full p-5 max-sm:gap-2 max-sm:p-3.5">
      <RiCheckboxCircleLine
        className="mt-0.5 size-5 shrink-0 text-accent-600 max-sm:size-[18px] dark:text-accent-400"
        aria-hidden
      />
      <span className="flex min-w-0 flex-col gap-0.5">
        <span className="text-[15px] leading-6 font-medium text-text-primary max-sm:text-[14px] max-sm:leading-5">
          {title}
        </span>
        <span className="text-[13px] leading-5 text-pretty text-text-secondary max-sm:text-[12px] max-sm:leading-[18px]">
          {note}
        </span>
      </span>
    </li>
  );
}

export function Included() {
  const { prices, format } = useCurrency();
  const [open, setOpen] = useState(false);
  const list = useId();
  const items = [{ title: `${prices.included} conversations`, note: "Every month, AI and human" }, ...first];

  return (
    <div className="relative flex flex-col items-center gap-6 px-5 pb-16 sm:px-12">
      <h2 className="text-[16px] leading-7 font-medium text-text-primary">
        Everything in your {format(prices.monthlyFee)}. Free to start, no card.
      </h2>
      <ul
        id={list}
        className="grid w-full grid-cols-2 gap-px overflow-hidden border border-border-button-default bg-separator-border md:grid-cols-3 lg:grid-cols-4"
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
        Other companies' prices are per month, from their own pricing pages, billed yearly where they offer it. Checked{" "}
        {PRICES_CHECKED}.
      </p>
    </div>
  );
}
