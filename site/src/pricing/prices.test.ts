import { describe, expect, it } from "vitest";

import { bill, MONTHLY_FEE, money, pricesIn, TYPICAL_OPERATOR_RUN, unitPrice } from "./prices";

const month = { conversations: 0, aiShare: 1, operator: 0, ownModel: false };

describe("bill in naira", () => {
  it("prices from the naira book, not converted dollars", () => {
    // The ₦12,500 plan, then 100 AI conversations past the included 300 at ₦100 each.
    const total = bill({ ...month, conversations: 400 }, "NGN").total;
    expect(total).toBe(22500);
    expect(money(total, "NGN")).toBe("₦22,500");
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
  it("charges the plan alone up to 300 conversations, whoever answers", () => {
    expect(MONTHLY_FEE).toBe(19);
    expect(bill(month).total).toBe(19);
    expect(bill({ ...month, conversations: 300 }).total).toBe(19);
    expect(bill({ ...month, conversations: 300, aiShare: 0.5 }).total).toBe(19);
    expect(bill({ ...month, conversations: 300, aiShare: 0 }).total).toBe(19);
  });

  it("includes AI conversations first, then human ones", () => {
    // 200 AI and 200 human: all the AI ones and 100 human ones are included.
    const bought = bill({ ...month, conversations: 400, aiShare: 0.5 });
    expect(bought.extraAi).toBe(0);
    expect(bought.extraHuman).toBe(100);
    expect(bought.total).toBeCloseTo(19 + 7.5);
  });

  it("steps down through the bands past the included ones", () => {
    // 200 at 15 cents, 500 at 12 cents, 500 at 8 cents.
    expect(bill({ ...month, conversations: 1500 }).total).toBeCloseTo(19 + 30 + 60 + 40);
  });

  it("prices extra AI conversations like human ones on the workspace's own key", () => {
    expect(bill({ ...month, conversations: 400, ownModel: true }).total).toBeCloseTo(19 + 7.5);
  });

  it("adds Operator runs on top of the plan", () => {
    const credits = (200 * TYPICAL_OPERATOR_RUN) / 100;
    expect(bill({ ...month, operator: 200 }).total).toBeCloseTo(19 + credits);
    expect(bill({ ...month, operator: 200, ownModel: true }).total).toBe(19);
  });
});
