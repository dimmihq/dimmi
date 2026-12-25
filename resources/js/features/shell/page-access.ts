/*
 * Who may see each page. A page is listed, and opens, only for people
 * holding one of the permissions it names; a page not named here is
 * everyone's, such as the person's own account pages. Workspace pages
 * need what reading them takes. Settings that configure the workspace
 * need what changing them takes: someone who can only look at a setting
 * has no reason to open it. The server checks every request on its own;
 * this keeps people from landing on pages that only refuse them.
 */
import type { DashboardNavSection } from "@/components/application/dashboard/dashboard-sidebar";

const access: Record<string, readonly string[]> = {
  // The workspace's pages.
  inbox: ["conversations:read"],
  reports: ["conversations:read"],
  agents: ["ai:read"],
  workflows: ["workflows:read"],
  procedures: ["ai_actions:read"],
  operator: ["ai:read"],
  "help-center": ["articles:read"],
  feedback: ["feedback:read"],
  changelog: ["changelog:read"],
  customers: ["contacts:read"],
  broadcasts: ["broadcasts:read"],
  series: ["series:read"],

  // Settings: the inbox and its channels.
  "settings-exports": ["exports:write", "conversations:export", "contacts:export"],
  "settings-inboxes": ["inboxes:manage"],
  "settings-tags": ["tags:manage"],
  "settings-saved-replies": ["conversations:write"],
  "settings-attributes": ["attributes:manage"],
  "settings-conversation-attributes": ["attributes:manage", "ai_agent:manage"],
  "settings-tickets": ["tickets:manage"],
  "settings-sla": ["tickets:manage"],
  "settings-office-hours": ["schedules:manage"],
  "settings-conversation-safety": ["settings:write"],
  "settings-conversation-ratings": ["settings:write"],
  "settings-messenger": ["widgets:manage"],
  "settings-email": ["email:manage", "email_signatures:manage_own"],
  "settings-integrations": ["integrations:manage", "channels:manage"],

  // Settings: AI, content and developers.
  "settings-agent": ["ai_agent:manage"],
  "settings-operator": ["ai_agent:manage"],
  "settings-actions": ["ai_actions:manage"],
  "settings-ai-providers": ["ai:keys"],
  "settings-help-centers": ["help_centers:manage"],
  "settings-screenshots": ["ai_actions:manage"],
  "settings-videos": ["ai_actions:manage"],
  "settings-knowledge": ["knowledge:manage"],
  "settings-changelog": ["help_centers:manage"],
  "settings-feedback": ["settings:write"],
  "settings-webhooks": ["webhooks:read"],
  "settings-identity": ["identity:manage"],

  // Settings: running the workspace.
  "settings-workspace": ["settings:write"],
  "settings-members": ["members:write"],
  "settings-teams": ["members:write"],
  "settings-roles": ["roles:manage"],
  "settings-workspace-security": ["security_policy:manage"],
  "settings-single-sign-on": ["sso:manage"],
  "settings-usage": ["billing:read"],
  "settings-billing": ["billing:read"],
  "settings-audit-log": ["audit_logs:read"],
};

/*
 * gated reports whether the page with the key needs a permission at all.
 */
export function gated(key: string): boolean {
  return key in access;
}

/*
 * canSee reports whether a person holding the permissions may see the
 * page with the key. Until their permissions are known, a page that
 * needs one stays hidden, so nothing shows and then goes away.
 */
export function canSee(key: string, permissions: readonly string[] | undefined): boolean {
  const needs = access[key];
  if (!needs) {
    return true;
  }

  return permissions !== undefined && needs.some((permission) => permissions.includes(permission));
}

/*
 * visibleSections keeps the rows the person may see, and drops a section
 * left with none.
 */
export function visibleSections(
  sections: DashboardNavSection[],
  permissions: readonly string[] | undefined,
): DashboardNavSection[] {
  return sections
    .map((section) => ({ ...section, items: section.items.filter((item) => canSee(item.key, permissions)) }))
    .filter((section) => section.items.length > 0);
}
