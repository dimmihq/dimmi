/*
 * dimmi cloud's price book and the bill it produces. A month has two parts.
 *
 * Customer conversations are graduated like tax brackets: each band's
 * conversations are charged at that band's price, and AI and human
 * conversations each run up their own bands. The first 100 of the month are
 * free. Bringing your own model key or ChatGPT plan prices every AI
 * conversation like a human one, because the model is then paid for.
 *
 * Operator runs (its threads, routines and simulation tests) spend AI
 * credits instead: what the model run cost dimmi, times the markup, with the first
 * $2 of the month free. On your own key a run costs nothing.
 * What a run costs depends on how much it does, so the calculator prices
 * each at a typical run.
 */

import book from "../../../resources/billing/price-books/2026-12.json";

export type Band = { upTo: number; ai: number; human: number };

/*
 * The site shows the price book new workspaces are billed on, in USD.
 * Every price lives in that one file, which the billing code reads too.
 */
const usd = book.currencies.USD;

/* Prices in cents for the conversations up to each band's limit. */
export const BANDS: Band[] = usd.bands.map((band) => ({ upTo: band.up_to, ai: band.ai, human: band.human }));

export const FREE_CONVERSATIONS = usd.free_conversations;
export const PUBLISHED_LIMIT = usd.published_limit;
export const EMAIL_PER_THOUSAND = usd.email_per_thousand / usd.minor_unit;

/* AI credits: model cost times the markup, with a free allowance in dollars. */
export const CREDIT_MARKUP = usd.credit_markup;
export const FREE_CREDITS = usd.free_credits / usd.minor_unit;
/* Cents a typical run spends on dimmi's model, markup included. */
export const TYPICAL_OPERATOR_RUN = usd.typical_operator_run;

/* Dollars for `count` conversations of one type, starting after `skip` free ones. */
function graduated(count: number, skip: number, price: (band: Band) => number): number {
  let cents = 0;
  let from = 0;
  for (const band of BANDS) {
    const inBand = Math.max(0, Math.min(count, band.upTo) - from);
    const free = Math.max(0, Math.min(skip, band.upTo) - from);
    cents += Math.max(0, inBand - free) * price(band);
    from = band.upTo;
  }
  // Past the published bands, the last band's price holds.
  const last = BANDS[BANDS.length - 1];
  cents += Math.max(0, count - Math.max(from, skip)) * price(last);
  return cents / 100;
}

export type Usage = {
  /* Customer conversations in the month. */
  conversations: number;
  /* Share of them the AI agent replies in, 0 to 1. */
  aiShare: number;
  /* Operator runs in the month: threads, routines and simulation tests. They spend AI credits. */
  operator: number;
  /* The workspace brings its own model key or ChatGPT plan. */
  ownModel: boolean;
};

export type Bill = {
  ai: number;
  human: number;
  aiCost: number;
  humanCost: number;
  /* What the free 100 saved. */
  waived: number;
  /* AI credits Operator runs spent, in dollars, before the allowance. */
  credits: number;
  /* What the free allowance covered. */
  freeCredits: number;
  creditsCost: number;
  total: number;
  custom: boolean;
};

export function bill(usage: Usage): Bill {
  const ai = Math.round(usage.conversations * usage.aiShare);
  const human = usage.conversations - ai;
  // The free 100 go to AI conversations first, then to human ones.
  const freeAi = Math.min(ai, FREE_CONVERSATIONS);
  const freeHuman = Math.min(human, FREE_CONVERSATIONS - freeAi);
  const aiPrice = (band: Band) => (usage.ownModel ? band.human : band.ai);
  const aiCost = graduated(ai, freeAi, aiPrice);
  const humanCost = graduated(human, freeHuman, (band) => band.human);
  const waived = graduated(ai, 0, aiPrice) + graduated(human, 0, (band) => band.human) - aiCost - humanCost;
  const credits = creditCents(usage) / 100;
  const freeCredits = Math.min(credits, FREE_CREDITS);
  const creditsCost = credits - freeCredits;
  return {
    ai,
    human,
    aiCost,
    humanCost,
    waived,
    credits,
    freeCredits,
    creditsCost,
    total: aiCost + humanCost + creditsCost,
    custom: ai > PUBLISHED_LIMIT || human > PUBLISHED_LIMIT,
  };
}

/* Cents of AI credits a month's Operator runs spend, at a typical run. */
function creditCents(usage: Usage): number {
  // On the workspace's own key the provider bills the tokens, and dimmi charges nothing.
  return usage.ownModel ? 0 : usage.operator * TYPICAL_OPERATOR_RUN;
}

export function dollars(value: number): string {
  // Rounded to the cent first, so float noise never adds a stray ".00".
  const rounded = Math.round(value * 100) / 100;
  const whole = Number.isInteger(rounded) || rounded >= 1000;
  return rounded.toLocaleString("en-US", {
    style: "currency",
    currency: "USD",
    minimumFractionDigits: whole ? 0 : 2,
    maximumFractionDigits: whole ? 0 : 2,
  });
}

export function cents(value: number): string {
  return `${value % 1 === 0 ? value : value.toFixed(1)}¢`;
}
