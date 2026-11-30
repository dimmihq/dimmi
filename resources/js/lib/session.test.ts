import { QueryClient } from "@tanstack/react-query";

import { type Me, meQuery } from "./api/auth";
import { startSession } from "./session";

describe("startSession", () => {
  it("forgets the last person's workspace data when someone signs out", () => {
    const client = new QueryClient();
    client.setQueryData(["workspace", "w1", "billing", "usage"], { total_minor: 500 });
    client.setQueryData(meQuery.queryKey, { user: { id: "u1" } } as unknown as Me);

    startSession(client, null);

    expect(client.getQueryData(["workspace", "w1", "billing", "usage"])).toBeUndefined();
    expect(client.getQueryData(meQuery.queryKey)).toBeNull();
  });

  it("keeps only the person who just signed in", () => {
    const client = new QueryClient();
    client.setQueryData(["workspace", "w1", "caller"], { member: { role: "owner" } });
    const next = { user: { id: "u2" } } as unknown as Me;

    startSession(client, next);

    expect(client.getQueryData(["workspace", "w1", "caller"])).toBeUndefined();
    expect(client.getQueryData(meQuery.queryKey)).toBe(next);
  });
});
