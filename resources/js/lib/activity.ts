/*
 * What a teammate did, told to the session recorder (./sessions) as a bare
 * name once the server accepted it: that a reply was sent, never the reply,
 * its customer or its conversation. Only the actions listed here are told.
 */
import { trackSession } from "./sessions";

const id = "[^/?]+";

const actions: [method: string, path: RegExp, name: string][] = [
  ["POST", new RegExp(`^/conversations/${id}/replies$`), "reply_sent"],
  ["POST", new RegExp(`^/conversations/${id}/notes$`), "note_added"],
  ["POST", new RegExp(`^/calls/${id}/answers$`), "call_answered"],
  ["POST", /^\/tickets$/, "ticket_created"],
  ["POST", new RegExp(`^/conversations/${id}/ticket$`), "ticket_created"],
  ["POST", /^\/workspaces$/, "workspace_created"],
  ["POST", /^\/invitations$/, "teammate_invited"],
  ["POST", /^\/inboxes$/, "inbox_created"],
  ["POST", /^\/widget-settings$/, "messenger_created"],
  ["PATCH", new RegExp(`^/widget-settings/${id}$`), "messenger_changed"],
  ["POST", /^\/email-addresses$/, "email_address_added"],
  ["POST", /^\/email-domains$/, "email_domain_added"],
  ["POST", /^\/channels\/[^/?]+(\/signups|\/accounts)?$/, "channel_connected"],
  ["POST", new RegExp(`^/integrations/${id}/(key-)?installations$`), "integration_started"],
  ["POST", /^\/help-centers$/, "help_center_created"],
  ["POST", new RegExp(`^/articles/${id}/(translations/${id}/)?publications$`), "article_published"],
  ["POST", new RegExp(`^/changelog-entries/${id}/publications$`), "changelog_published"],
  ["POST", new RegExp(`^/ai/agents/${id}/publications$`), "agent_published"],
  ["POST", new RegExp(`^/ai/actions/${id}/publications$`), "ai_action_published"],
  ["POST", /^\/ai\/keys$/, "ai_key_added"],
  ["POST", new RegExp(`^/procedures/${id}/publications$`), "procedure_published"],
  ["POST", new RegExp(`^/workflows/${id}/publications$`), "workflow_published"],
  ["POST", /^\/knowledge\/uploads$/, "knowledge_uploaded"],
  ["POST", new RegExp(`^/broadcasts/${id}/send$`), "broadcast_sent"],
  ["POST", new RegExp(`^/series/${id}/publications$`), "series_published"],
  ["POST", /^\/operator\/threads$/, "operator_asked"],
  ["POST", new RegExp(`^/operator/threads/${id}/messages$`), "operator_asked"],
  ["POST", /^\/imports$/, "import_started"],
  ["POST", /^\/tokens$/, "api_token_created"],
  ["POST", /^\/webhook-endpoints$/, "webhook_added"],
  ["POST", /^\/billing\/card-check-confirmations$/, "card_added"],
];

/** The action a call the server accepted stands for, or none. */
export function activityOf(method: string, path: string): string | undefined {
  const bare = path.split("?")[0];

  return actions.find(([verb, pattern]) => verb === method && pattern.test(bare))?.[2];
}

/** Tells the recorder about the action a call stands for, if it is one. */
export function recordActivity(method: string, path: string): void {
  const name = activityOf(method, path);
  if (name) {
    trackSession(name);
  }
}
