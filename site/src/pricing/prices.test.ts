import { describe, expect, it } from "vitest";

import { bill, FREE_CREDITS, OWN_KEY_RUN, TYPICAL_OPERATOR_RUN } from "./prices";

describe("bill", () => {
  it("keeps Operator out of the conversation count and the free 100", () => {
    const month = bill({ conversations: 100, aiShare: 1, operator: 200, ownModel: false });
    expect(month.ai).toBe(100);
    expect(month.aiCost).toBe(0);
  });

  it("charges Operator runs in credits past the free allowance", () => {
    const month = bill({ conversations: 0, aiShare: 0, operator: 200, ownModel: false });
    const credits = (200 * TYPICAL_OPERATOR_RUN) / 100;
    expect(month.credits).toBeCloseTo(credits);
    expect(month.freeCredits).toBe(FREE_CREDITS);
    expect(month.total).toBeCloseTo(credits - FREE_CREDITS);
  });

  it("charges a flat platform fee per run on the workspace's own key", () => {
    const month = bill({ conversations: 0, aiShare: 0, operator: 500, ownModel: true });
    expect(month.credits).toBeCloseTo((500 * OWN_KEY_RUN) / 100);
    expect(month.total).toBeCloseTo((500 * OWN_KEY_RUN) / 100 - FREE_CREDITS);
  });

  it("charges nothing for credits inside the allowance", () => {
    const month = bill({ conversations: 0, aiShare: 0, operator: 10, ownModel: false });
    expect(month.creditsCost).toBe(0);
    expect(month.total).toBe(0);
  });
});
