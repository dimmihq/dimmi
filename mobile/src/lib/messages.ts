/*
 * How a thread's cached pages change as messages arrive, and how they
 * read as one list.
 */
import type { InfiniteData } from "@tanstack/react-query";

import type { Message } from "./api/inbox";

type Pages = InfiniteData<{ data: Message[] }>;

/*
 * withMessage puts a message into the thread: in place when it is there
 * already, else at the end of the newest page.
 */
export function withMessage<T extends Pages>(cached: T, message: Message): T {
  let found = false;
  const pages = cached.pages.map((page) => {
    if (!page.data.some((m) => m.id === message.id)) {
      return page;
    }
    found = true;

    return { ...page, data: page.data.map((m) => (m.id === message.id ? { ...m, ...message } : m)) };
  });
  const [newest, ...older] = pages;
  if (!found && newest) {
    return { ...cached, pages: [{ ...newest, data: [...newest.data, message] }, ...older] };
  }

  return { ...cached, pages };
}

export function withoutMessage<T extends Pages>(cached: T, id: string): T {
  return { ...cached, pages: cached.pages.map((page) => ({ ...page, data: page.data.filter((m) => m.id !== id) })) };
}

/*
 * newestFirst lists every loaded message from the newest back, the order
 * a thread that grows upwards draws them in.
 */
export function newestFirst(cached: Pages | undefined): Message[] {
  const seen = new Set<string>();

  return (cached?.pages ?? [])
    .flatMap((page) => [...page.data].reverse())
    .filter((message) => !seen.has(message.id) && seen.add(message.id));
}
