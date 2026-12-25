/*
 * The workspace the person works in: what they may do there, whether
 * calls ring them, and the teammates and teams work goes to.
 */
import { queryOptions } from "@tanstack/react-query";

import { request } from "./client";

export interface Caller {
  id: string;
  permissions: string[];
  conversation_access: string;
  availability: "online" | "away";
}

export interface Member {
  id: string;
  status: string;
  user: { name: string; avatar_url: string | null };
}

export const workspaceKeys = {
  caller: (workspace: string) => ["workspace", workspace, "caller"] as const,
  members: (workspace: string) => ["workspace", workspace, "members"] as const,
};

export function callerQuery(workspace: string) {
  return queryOptions({
    queryKey: workspaceKeys.caller(workspace),
    queryFn: async () => (await request<{ member: Caller | null }>("GET", "/me", undefined, { workspace })).member,
    staleTime: 60_000,
  });
}

export function membersQuery(workspace: string) {
  return queryOptions({
    queryKey: workspaceKeys.members(workspace),
    queryFn: () => request<Member[]>("GET", "/members?filter[status]=active&limit=100", undefined, { workspace }),
    staleTime: 60_000,
  });
}

export function setAvailability(workspace: string, availability: Caller["availability"]) {
  return request<unknown>("PATCH", "/members/me", { availability }, { workspace });
}
