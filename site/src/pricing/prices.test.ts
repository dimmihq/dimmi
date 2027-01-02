import { describe, expect, it } from "vitest";

import { bill, FREE_CREDITS, money, pricesIn, TYPICAL_OPERATOR_RUN, unitPrice } from "./prices";

describe("bill in naira", () => {
  it("prices from the naira book, not converted dollars", () => {
    const month = bill({ conversations: 400, aiShare: 1, operator: 0, ownModel: false }, "NGN");
    // 400 AI conversations at ₦100 each.
    expect(month.total).toBe(40000);
    expect(money(month.total, "NGN")).toBe("₦40,000");
  });

  it("names a unit price in naira", () => {
    expect(unitPrice(10000, "NGN")).toBe("₦100");
    expect(unitPrice(15, "USD")).toBe("15¢");
  });

  it("converts dollars at the book's rate", () => {
    expect(pricesIn("NGN").perDollar).toBe(1500);
    expect(pricesIn("USD").perDollar).toBe(1);
  });
});

describe("bill", () => {
  it("keeps Operator out of the conversation count and the free 100", () => {
    const month = bill({ conversations: 100, aiShare: 1, operator: 200, ownModel: false, firstMonth: true });
    expect(month.ai).toBe(100);
    expect(month.aiCost).toBe(0);
  });

  it("gives the free 100 in the first month only", () => {
    const usage = { conversations: 300, aiShare: 1, operator: 0, ownModel: false };
    expect(bill({ ...usage, firstMonth: true }).total).toBe(30);
    expect(bill(usage).total).toBe(45);
    expect(bill(usage).waived).toBe(0);
  });

  it("gives the free credits in the first month only", () => {
    const usage = { conversations: 0, aiShare: 0, operator: 200, ownModel: false };
    const month = bill({ ...usage, firstMonth: true });
    const credits = (200 * TYPICAL_OPERATOR_RUN) / 100;
    expect(month.credits).toBeCloseTo(credits);
    expect(month.freeCredits).toBe(FREE_CREDITS);
    expect(month.total).toBeCloseTo(credits - FREE_CREDITS);
    expect(bill(usage).freeCredits).toBe(0);
    expect(bill(usage).total).toBeCloseTo(credits);
  });

  it("charges nothing for Operator runs on the workspace's own key", () => {
    const month = bill({ conversations: 0, aiShare: 0, operator: 500, ownModel: true });
    expect(month.credits).toBe(0);
    expect(month.total).toBe(0);
  });

  it("charges nothing for credits inside the allowance", () => {
    const month = bill({ conversations: 0, aiShare: 0, operator: 10, ownModel: false, firstMonth: true });
    expect(month.creditsCost).toBe(0);
    expect(month.total).toBe(0);
  });
});
