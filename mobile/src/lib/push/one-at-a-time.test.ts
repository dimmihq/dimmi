import { expect, it } from "vitest";

import { oneAtATime } from "./one-at-a-time";

it("never runs twice at once, and shares the run that waits", async () => {
  let [now, most, runs] = [0, 0, 0];
  const run = oneAtATime(async () => {
    now += 1;
    most = Math.max(most, now);
    await new Promise((resolve) => setTimeout(resolve, 5));
    now -= 1;
    runs += 1;

    return runs;
  });

  expect(await Promise.all([run(), run(), run()])).toEqual([1, 2, 2]);
  expect(most).toBe(1);
  expect(await run()).toBe(3);
});

it("goes on after a run that failed", async () => {
  let runs = 0;
  const run = oneAtATime(async () => {
    runs += 1;
    if (runs === 1) {
      throw new Error("offline");
    }

    return runs;
  });

  const [first, second] = await Promise.allSettled([run(), run()]);
  expect(first.status).toBe("rejected");
  expect(second).toEqual({ status: "fulfilled", value: 2 });
});
