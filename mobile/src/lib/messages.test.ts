import { describe, expect, it } from "vitest";

import type { Message } from "./api/inbox";
import { newestFirst, withMessage, withoutMessage } from "./messages";

const message = (id: string, body = id) => ({ id, body }) as unknown as Message;
const cached = {
  pages: [{ data: [message("3"), message("4")] }, { data: [message("1"), message("2")] }],
  pageParams: [null],
};
const ids = (messages: Message[]) => messages.map((m) => m.id).join("");

describe("thread pages", () => {
  it("adds a new message at the newest end", () => {
    expect(ids(newestFirst(withMessage(cached, message("5"))))).toBe("54321");
  });

  it("changes a message it has in place", () => {
    const next = withMessage(cached, message("2", "edited"));

    expect(ids(newestFirst(next))).toBe("4321");
    expect(next.pages[1]?.data[1]).toMatchObject({ body: "edited" });
  });

  it("takes a message out", () => {
    expect(ids(newestFirst(withoutMessage(cached, "3")))).toBe("421");
  });

  it("lists a message two pages share once", () => {
    expect(ids(newestFirst({ ...cached, pages: [...cached.pages, { data: [message("1")] }] }))).toBe("4321");
  });
});
