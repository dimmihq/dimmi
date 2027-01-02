/*
 * A bill's lines, one row each with what it counts and its amount, and
 * the total under them. The usage page and an invoice show the same rows.
 */
import { type BillingCurrency, type BillingLine, formatMoney } from "@/lib/api/billing";

import { Row } from "./layout";

function detail(line: BillingLine): string | undefined {
  if (line.kind === "free_credits" || line.kind === "carried") {
    return undefined;
  }
  if (line.rate === "free" || line.rate === "included") {
    return `${line.quantity.toLocaleString()} used`;
  }
  if (line.kind === "credits") {
    return "What the models cost us for these runs, times 2";
  }
  if (line.rate) {
    return `${line.quantity.toLocaleString()} × ${line.rate}`;
  }

  return undefined;
}

function amount(line: BillingLine, currency: BillingCurrency): string {
  if (line.rate === "free" || line.rate === "included") {
    return line.rate;
  }
  if (line.amount_minor < 0) {
    return `−${formatMoney(-line.amount_minor, currency)}`;
  }

  return formatMoney(line.amount_minor, currency);
}

export function BillingLines({
  lines,
  currency,
  totalLabel,
  totalMinor,
}: {
  lines: BillingLine[];
  currency: BillingCurrency;
  totalLabel: string;
  totalMinor: number;
}) {
  return (
    <>
      {lines.map((line) => (
        <Row key={`${line.kind}-${line.description}`} label={line.description} description={detail(line)}>
          <span
            className={
              line.amount_minor <= 0
                ? "text-body-regular text-text-secondary tabular-nums"
                : "text-body-regular text-text-primary tabular-nums"
            }
          >
            {amount(line, currency)}
          </span>
        </Row>
      ))}
      <Row label={<span className="text-body-medium">{totalLabel}</span>}>
        <span className="text-body-medium text-text-primary tabular-nums">{formatMoney(totalMinor, currency)}</span>
      </Row>
    </>
  );
}
