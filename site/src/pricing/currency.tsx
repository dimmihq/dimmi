/*
 * The currency the pricing page shows: US dollars or naira. Naira has
 * prices of its own, set for the Nigerian market, not dollars converted.
 * A visitor in Nigeria sees naira first; the switch changes every price
 * on the page at once, and the choice is remembered on this browser.
 * Prices other companies publish in dollars are converted at the rate
 * the price book names, so the comparisons stay like for like.
 */
import { createContext, type ReactNode, useContext, useEffect, useState } from "react";

import { cx } from "@/utils/cx";

import { CURRENCIES, type Currency, money, pricesIn, unitPrice } from "./prices";

const remembered = "dimmi.pricing.currency";

const CurrencyContext = createContext<{ currency: Currency; choose: (next: Currency) => void }>({
  currency: "USD",
  choose: () => undefined,
});

/*
 * firstCurrency is what a visitor sees before choosing: what they chose
 * last time, else naira for a browser set to Nigerian time.
 */
function firstCurrency(): Currency {
  try {
    const saved = window.localStorage.getItem(remembered);
    if (saved === "USD" || saved === "NGN") {
      return saved;
    }
  } catch {
    // Storage can be off; fall through to the time zone.
  }

  return Intl.DateTimeFormat().resolvedOptions().timeZone === "Africa/Lagos" ? "NGN" : "USD";
}

export function CurrencyProvider({ children }: { children: ReactNode }) {
  // The page is prerendered in dollars; the visitor's own currency follows once it loads.
  const [currency, setCurrency] = useState<Currency>("USD");

  useEffect(() => {
    setCurrency(firstCurrency());
  }, []);

  const choose = (next: Currency) => {
    setCurrency(next);
    try {
      window.localStorage.setItem(remembered, next);
    } catch {
      // Not remembered, still switched.
    }
  };

  return <CurrencyContext.Provider value={{ currency, choose }}>{children}</CurrencyContext.Provider>;
}

/*
 * useCurrency returns the currency on show, its prices, and formatters
 * for an amount, a unit price, and a dollar amount converted into it.
 */
export function useCurrency() {
  const { currency, choose } = useContext(CurrencyContext);
  const prices = pricesIn(currency);

  return {
    currency,
    choose,
    prices,
    format: (value: number) => money(value, currency),
    // A million or more, shortened, such as ₦2.3M, where room is tight.
    short: (value: number) =>
      value >= 1_000_000
        ? `${currency === "USD" ? "$" : "₦"}${Intl.NumberFormat("en-US", { notation: "compact", maximumFractionDigits: 1 }).format(value)}`
        : money(value, currency),
    unit: (minor: number) => unitPrice(minor, currency),
    fromDollars: (value: number) => value * prices.perDollar,
  };
}

const labels: Record<Currency, string> = { USD: "USD $", NGN: "NGN ₦" };

export function CurrencySwitch({ className }: { className?: string }) {
  const { currency, choose } = useCurrency();

  return (
    <fieldset
      aria-label="Currency"
      className={cx(
        "inline-flex gap-1 rounded-lg border border-border-button-default bg-background-secondary-default p-1",
        className,
      )}
    >
      {CURRENCIES.map((option) => (
        <button
          key={option}
          type="button"
          aria-pressed={option === currency}
          onClick={() => choose(option)}
          className={cx(
            "cursor-pointer rounded-md px-3 py-1.5 text-[13px] leading-5 font-medium outline-none transition-colors focus-visible:ring-2 focus-visible:ring-border-focus-ring",
            option === currency
              ? "bg-background-full text-text-primary shadow-xs"
              : "text-text-secondary hover:text-text-primary",
          )}
        >
          {labels[option]}
        </button>
      ))}
    </fieldset>
  );
}
