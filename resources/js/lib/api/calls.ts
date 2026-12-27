/*
 * Voice calls from the messenger that ring the team: picking one up, and
 * leaving it to somebody else.
 */
import { queryOptions } from "@tanstack/react-query";

import type { Ticket } from "../../../widget/lib/call/line";
import { request } from "./client";

/*
 * RingingCall is a call waiting for a teammate, as it is announced to
 * everyone it rings for.
 */
export interface RingingCall {
  call_id: string;
  conversation_id: string;
  visitor: { name: string };
  expires_at: string;
}

/*
 * WaitingCall is a caller in the queue. ringing says that the call rings
 * for somebody now.
 */
export interface WaitingCall {
  id: string;
  conversation_id: string;
  visitor: string | null;
  ringing: boolean;
  queued_at: string;
}

/*
 * waitingCallsQuery is the callers waiting for a teammate, the one who
 * waited longest first.
 */
export function waitingCallsQuery(workspace: string) {
  return queryOptions({
    queryKey: ["workspace", workspace, "waiting-calls"],
    queryFn: () => request<WaitingCall[]>("GET", "/calls/waiting", undefined, { workspace }),
  });
}

/*
 * answerCall takes a waiting or ringing call for the person asking. Only
 * the first to ask gets it; anyone later is refused with call_taken.
 */
export function answerCall(workspace: string, call: string): Promise<Ticket> {
  return request<Ticket>("POST", `/calls/${encodeURIComponent(call)}/answers`, undefined, { workspace });
}

export function declineCall(workspace: string, call: string): Promise<void> {
  return request<void>("POST", `/calls/${encodeURIComponent(call)}/declines`, undefined, { workspace });
}
