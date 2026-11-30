/*
 * The currency the pricing page shows, shared by every part of the page,
 * and the formatters that go with it. The provider and the switch live in
 * currency.tsx.
 */
import { createContext, useContext } from "react";

import { type Currency, money, pricesIn, unitPrice } from "./prices";

export const CurrencyContext = createContext<{ currency: Currency; choose: (next: Currency) => void }>({
  currency: "USD",
  choose: () => undefined,
});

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
