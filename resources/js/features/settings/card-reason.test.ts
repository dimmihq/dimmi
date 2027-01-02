import type { BillingLine, BillingUsage } from "@/lib/api/billing";

import { cardReason } from "./card-reason";

function line(kind: BillingLine["kind"], amount: number): BillingLine {
  return { kind, description: "", quantity: 1, rate: "", amount_minor: amount };
}

function usage(...lines: BillingLine[]): BillingUsage {
  return {
    object: "billing_usage",
    period_start: "2026-12-01T00:00:00Z",
    period_end: "2027-01-01T00:00:00Z",
    currency: "USD",
    price_book: "2027-02",
    counts: {
      ai_conversations: 1,
      ai_on_own_key: 0,
      human_conversations: 0,
      extra_ai_units: 0,
      credit_runs: 0,
      emails: 0,
      videos: 0,
    },
    free_conversations: 100,
    free_conversations_once: true,
    free_conversations_used: 100,
    lines,
    total_minor: lines.reduce((total, { amount_minor }) => total + amount_minor, 0),
    free_ends_at: "2026-12-31T00:00:00Z",
    free_ended: false,
    included_videos: 3,
    included_conversations: 300,
    included_conversations_used: 0,
    plan_amount_minor: 1900,
    plan_started_at: null,
    plan_billed_until: null,
  };
}

const unknown = "Acme used a paid feature, or tried to send a broadcast, without a card on file.";

describe("cardReason", () => {
  it("names a voice call made inside the free conversations", () => {
    expect(cardReason("Acme", usage(line("free_conversations", 0), line("voice_calls", 1)))).toBe(
      "Acme owes $0.01 so far this month for voice calls.",
    );
  });

  it("names conversations once, whoever answered them", () => {
    expect(cardReason("Acme", usage(line("conversations_ai", 750), line("conversations_human", 75)))).toBe(
      "Acme owes $8.25 so far this month for conversations past the free ones.",
    );
  });

  it("lists every cause and leaves out credits the allowance covered", () => {
    const bill = usage(line("credits", 150), line("free_credits", -150), line("videos", 40), line("email", 60));

    expect(cardReason("Acme", bill)).toBe(
      "Acme owes $1 so far this month for tutorial videos past the free ones and broadcast and series emails.",
    );
  });

  it("names the plan once the free start is over, whatever else is owed", () => {
    expect(cardReason("Acme", { ...usage(line("voice_calls", 100)), free_ended: true })).toBe(
      "Acme's free start is over. The plan is $19 a month, with 300 conversations included.",
    );
  });

  it("names no cause when nothing is owed or the bill can't be read", () => {
    expect(cardReason("Acme", usage())).toBe(unknown);
    expect(cardReason("Acme")).toBe(unknown);
  });
});
