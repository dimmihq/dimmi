/*
 * Tickets: the list, one ticket and changes to it, the workspace's types
 * and states, and a conversation turned into a ticket.
 */
import { infiniteQueryOptions, queryOptions } from "@tanstack/react-query";

import { request, requestBody } from "./client";
import type { Priority, SLAClock } from "./inbox";

export type StateGroup = "submitted" | "in_progress" | "waiting_customer" | "waiting_team" | "resolved";

export interface TicketState {
  id: string;
  name: string;
  group: StateGroup;
  archived_at?: string | null;
}

export interface TicketType {
  id: string;
  kind: "customer" | "back_office" | "tracker";
  name: string;
  icon: string;
  state_ids: string[];
  archived_at: string | null;
}

export interface Ticket {
  id: string;
  reference: string;
  type_id: string;
  type: { name: string; icon: string; kind: TicketType["kind"] };
  state: TicketState;
  title: string;
  description: string;
  priority: Priority;
  assignee_id: string | null;
  conversation_id: string | null;
  version: number;
  updated_at: string;
  sla_clocks?: SLAClock[];
}

export interface TicketChange {
  state_id?: string;
  assignee_id?: string | null;
  priority?: Priority;
}

export const ticketKeys = {
  all: (workspace: string) => ["workspace", workspace, "tickets"] as const,
  one: (workspace: string, id: string) => ["workspace", workspace, "tickets", "one", id] as const,
  conversation: (workspace: string, id: string) => ["workspace", workspace, "tickets", "conversation", id] as const,
};

export function ticketTypesQuery(workspace: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "ticket-types"],
    queryFn: () => request<TicketType[]>("GET", "/ticket-types", undefined, { workspace }),
    staleTime: 5 * 60_000,
  });
}

export function ticketStatesQuery(workspace: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "ticket-states"],
    queryFn: () => request<TicketState[]>("GET", "/ticket-states", undefined, { workspace }),
    staleTime: 5 * 60_000,
  });
}

export function ticketsQuery(workspace: string, search: string) {
  return infiniteQueryOptions({
    queryKey: [...ticketKeys.all(workspace), "list", search],
    queryFn: ({ pageParam }) => {
      const params = new URLSearchParams({ limit: "30" });
      if (search) {
        params.set("q", search);
      } else {
        params.set("active", "true");
      }
      if (pageParam) {
        params.set("cursor", pageParam);
      }

      return requestBody<Ticket[]>("GET", `/tickets?${params.toString()}`, undefined, { workspace });
    },
    initialPageParam: "",
    getNextPageParam: (page) => page.meta?.next_cursor || undefined,
  });
}

export function ticketQuery(workspace: string, id: string) {
  return queryOptions({
    queryKey: ticketKeys.one(workspace, id),
    queryFn: () => request<Ticket>("GET", `/tickets/${encodeURIComponent(id)}`, undefined, { workspace }),
  });
}

export function conversationTicketQuery(workspace: string, conversation: string) {
  return queryOptions({
    queryKey: ticketKeys.conversation(workspace, conversation),
    queryFn: async () =>
      (
        await request<{ ticket: Ticket | null }>(
          "GET",
          `/conversations/${encodeURIComponent(conversation)}/tickets`,
          undefined,
          { workspace },
        )
      ).ticket,
  });
}

/*
 * updateTicket changes a ticket only if nobody changed it since it was
 * read.
 */
export function updateTicket(workspace: string, ticket: Pick<Ticket, "id" | "version">, change: TicketChange) {
  return request<Ticket>("PATCH", `/tickets/${encodeURIComponent(ticket.id)}`, change, {
    workspace,
    headers: { "If-Match": `"${ticket.version}"` },
  });
}

export function makeTicket(workspace: string, conversation: string, type: string) {
  return request<Ticket>(
    "POST",
    `/conversations/${encodeURIComponent(conversation)}/ticket`,
    { type_id: type },
    { workspace },
  );
}
