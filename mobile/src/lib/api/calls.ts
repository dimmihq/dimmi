/*
 * Voice calls from the messenger that ring the team: picking one up, and
 * leaving it to somebody else.
 */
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
 * Ticket is the server's answer to picking up: where to connect, and a
 * token good for one connection.
 */
export interface Ticket {
  id: string;
  url: string;
  protocol: string;
  token: string;
}

/*
 * answerCall takes the call for the person asking. Only the first to ask
 * gets it; anyone later is refused with call_taken.
 */
export function answerCall(workspace: string, call: string) {
  return request<Ticket>("POST", `/calls/${encodeURIComponent(call)}/answers`, undefined, { workspace });
}

export function declineCall(workspace: string, call: string) {
  return request<void>("POST", `/calls/${encodeURIComponent(call)}/declines`, undefined, { workspace });
}
