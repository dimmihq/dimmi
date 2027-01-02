/*
 * dimmi cloud's price book and the bill it produces. A month has three parts.
 *
 * The plan is a flat monthly price. It includes every seat and the month's
 * first 300 customer conversations, answered by the AI agent or by people.
 *
 * Conversations past those are graduated like tax brackets: each band's
 * conversations are charged at that band's price, and AI and human
 * conversations each run up their own bands. The included ones go to AI
 * first. Bringing your own model key or ChatGPT plan prices every extra AI
 * conversation like a human one, because the model is then paid for.
 *
 * Operator runs (its threads, routines and simulation tests) spend AI
 * credits instead: what the model run cost dimmi, times the markup, with a
 * workspace's first $2 free, once. On your own key a run costs nothing.
 * What a run costs depends on how much it does, so the calculator prices
 * each at a typical run.
 *
 * A new workspace starts free: its first 100 conversations or first 30
 * days, whichever ends first.
 */

import book from "../../../resources/billing/price-books/2027-02.json";

export type Band = { upTo: number; ai: number; human: number };

/*
 * The site shows the price book new workspaces are billed on, in USD or
 * in naira, which has prices of its own rather than converted ones.
 * Every price lives in that one file, which the billing code reads too.
 */
export type Currency = keyof typeof book.currencies;
export const CURRENCIES: Currency[] = ["USD", "NGN"];

const usd = book.currencies.USD;

/* Prices in cents for the conversations up to each band's limit. */
export const BANDS: Band[] = usd.bands.map((band) => ({ upTo: band.up_to, ai: band.ai, human: band.human }));

/* The monthly plan in dollars, and the conversations it includes. */
export const MONTHLY_FEE = usd.monthly_fee / usd.minor_unit;
export const INCLUDED_CONVERSATIONS = usd.included_conversations;

/* The free start: this many conversations or this many days, whichever ends first. */
export const FREE_CONVERSATIONS = usd.free_conversations;
export const FREE_DAYS = usd.free_days;
export const PUBLISHED_LIMIT = usd.published_limit;
export const EMAIL_PER_THOUSAND = usd.email_per_thousand / usd.minor_unit;

/* AI credits: model cost times the markup, with a free allowance in dollars. */
export const CREDIT_MARKUP = usd.credit_markup;
export const FREE_CREDITS = usd.free_credits / usd.minor_unit;
/* Cents a typical run spends on dimmi's model, markup included. */
export const TYPICAL_OPERATOR_RUN = usd.typical_operator_run;

/*
 * A currency's prices. Band prices and the typical run are in the
 * currency's minor unit, cents or kobo; the rest in whole units.
 * perDollar converts a price quoted in dollars, such as a competitor's.
 */
export type PriceList = {
  currency: Currency;
  monthlyFee: number;
  included: number;
  bands: Band[];
  free: number;
  freeDays: number;
  videos: number;
  freeVideos: number;
  videoPrice: number;
  publishedLimit: number;
  emailPerThousand: number;
  freeCredits: number;
  typicalRun: number;
  /* The AI cost, in the minor unit, that counts as one more conversation in a thread. */
  aiCostPerConversation: number;
  perDollar: number;
};

export function pricesIn(currency: Currency): PriceList {
  const c = book.currencies[currency];
  return {
    currency,
    monthlyFee: c.monthly_fee / c.minor_unit,
    included: c.included_conversations,
    bands: c.bands.map((band) => ({ upTo: band.up_to, ai: band.ai, human: band.human })),
    free: c.free_conversations,
    freeDays: c.free_days,
    videos: c.included_videos,
    freeVideos: c.free_videos,
    videoPrice: c.video_price / c.minor_unit,
    publishedLimit: c.published_limit,
    emailPerThousand: c.email_per_thousand / c.minor_unit,
    freeCredits: c.free_credits / c.minor_unit,
    typicalRun: c.typical_operator_run,
    aiCostPerConversation: (c.ai_micros_per_conversation * c.usd_rate) / 1_000_000,
    perDollar: c.usd_rate / c.minor_unit,
  };
}

/* Whole units for `count` conversations of one type, starting after `skip` included ones. */
function graduated(bands: Band[], count: number, skip: number, price: (band: Band) => number): number {
  let minor = 0;
  let from = 0;
  for (const band of bands) {
    const inBand = Math.max(0, Math.min(count, band.upTo) - from);
    const included = Math.max(0, Math.min(skip, band.upTo) - from);
    minor += Math.max(0, inBand - included) * price(band);
    from = band.upTo;
  }
  // Past the published bands, the last band's price holds.
  const last = bands[bands.length - 1];
  minor += Math.max(0, count - Math.max(from, skip)) * price(last);
  return minor / 100;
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
  /* The monthly plan. */
  fee: number;
  /* Conversations past the included ones, and what they cost. */
  extraAi: number;
  extraHuman: number;
  aiCost: number;
  humanCost: number;
  /* AI credits Operator runs spent, in whole units. */
  credits: number;
  total: number;
  custom: boolean;
};

/* The month's bill, in whole units of the currency: dollars or naira. */
export function bill(usage: Usage, currency: Currency = "USD"): Bill {
  const list = pricesIn(currency);
  const ai = Math.round(usage.conversations * usage.aiShare);
  const human = usage.conversations - ai;
  // The included conversations go to AI ones first, then to human ones.
  const includedAi = Math.min(ai, list.included);
  const includedHuman = Math.min(human, list.included - includedAi);
  const aiCost = graduated(list.bands, ai, includedAi, (band) => (usage.ownModel ? band.human : band.ai));
  const humanCost = graduated(list.bands, human, includedHuman, (band) => band.human);
  // On the workspace's own key the provider bills the tokens, and dimmi charges nothing.
  const credits = usage.ownModel ? 0 : (usage.operator * list.typicalRun) / 100;
  return {
    ai,
    human,
    fee: list.monthlyFee,
    extraAi: ai - includedAi,
    extraHuman: human - includedHuman,
    aiCost,
    humanCost,
    credits,
    total: list.monthlyFee + aiCost + humanCost + credits,
    custom: ai > list.publishedLimit || human > list.publishedLimit,
  };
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

/* An amount in whole units of the currency, as the site shows it. */
export function money(value: number, currency: Currency): string {
  if (currency === "USD") {
    return dollars(value);
  }
  return `₦${Math.round(value).toLocaleString("en-US")}`;
}

/* A per-conversation or per-run price, given in the currency's minor unit. */
export function unitPrice(minor: number, currency: Currency): string {
  return currency === "USD" ? cents(minor) : money(minor / 100, currency);
}
