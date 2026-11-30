/*
 * The pricing page's bar picture for a cost that isn't a conversation bill,
 * such as licence fees on your own server: pick an option, and dimmi and
 * the rival are drawn on one scale with the difference above them.
 */
import { useState } from "react";

import { cx } from "@/utils/cx";

import { dollars } from "../pricing/prices";

export type CostOption = { label: string; caption: string; dimmi: number; rival: number };

export function CostBars({
  rival,
  label,
  options,
  start = 0,
}: {
  rival: string;
  label: string;
  options: CostOption[];
  start?: number;
}) {
  const [picked, setPicked] = useState(start);
  const option = options[picked];
  const highest = Math.max(option.dimmi, option.rival);
  const saved = option.rival - option.dimmi;

  return (
    <div className="flex flex-col gap-8 rounded-xl border border-border-button-default bg-background-full p-5 sm:p-8">
      <div className="flex flex-col gap-5 lg:flex-row lg:items-end lg:justify-between">
        <div className="flex flex-col gap-1">
          <span className="text-[14px] leading-5 text-text-secondary">{option.caption}</span>
          <span className="text-[32px] leading-10 font-medium tracking-[-0.02em] text-text-primary tabular-nums">
            {dollars(saved)} less <span className="text-text-tertiary">a month than {rival}</span>
          </span>
        </div>
        <fieldset
          aria-label={label}
          className="m-0 grid min-w-0 grid-flow-col gap-1 rounded-lg border-0 bg-background-secondary-default p-1 lg:flex"
        >
          {options.map((o, i) => (
            <button
              key={o.label}
              type="button"
              aria-pressed={i === picked}
              onClick={() => setPicked(i)}
              className={cx(
                "cursor-pointer rounded-md px-1 py-1.5 text-[13px] leading-5 font-medium tabular-nums outline-none transition-colors focus-visible:ring-2 focus-visible:ring-border-focus-ring sm:px-3",
                i === picked
                  ? "bg-background-full text-text-primary shadow-xs"
                  : "text-text-secondary hover:text-text-primary",
              )}
            >
              {o.label}
            </button>
          ))}
        </fieldset>
      </div>
      <ul className="flex flex-col gap-3">
        <Row name="dimmi" total={option.dimmi} highest={highest} own />
        <Row name={rival} total={option.rival} highest={highest} />
      </ul>
    </div>
  );
}

function Row({ name, total, highest, own = false }: { name: string; total: number; highest: number; own?: boolean }) {
  return (
    <li className="grid grid-cols-[104px_1fr_72px] items-center gap-3 text-[15px] leading-6 sm:grid-cols-[120px_1fr_88px]">
      <span className={cx("truncate", own ? "font-medium text-text-primary" : "text-text-secondary")}>{name}</span>
      <span className="h-3 overflow-hidden rounded-full bg-background-secondary-default">
        <span
          className={cx(
            "block h-full rounded-full transition-[width] duration-500 ease-out",
            own ? "bg-accent-500" : "bg-foreground-icon-tertiary/50",
          )}
          style={{ width: `${Math.max(1.5, (total / highest) * 100)}%` }}
        />
      </span>
      <span className={cx("text-end tabular-nums", own ? "font-medium text-text-primary" : "text-text-secondary")}>
        {dollars(Math.round(total))}
      </span>
    </li>
  );
}
