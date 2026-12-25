/*
 * Where the app's pages live and how the sidebar lists them. The app has
 * two sidebars: the workspace's, with the inbox first since answering
 * customers is the job, and the settings', which replaces it while the
 * person is in settings, as Linear and Productlane do. Every page has a
 * title and a line on what it is for, which the page shows until the
 * feature is built.
 */
import {
  RiAlarmLine,
  RiArrowLeftLine,
  RiAtLine,
  RiBankCardLine,
  RiBarChart2Line,
  RiBarChartBoxLine,
  RiBookOpenLine,
  RiChatQuoteLine,
  RiChatSmile3Line,
  RiContactsBook3Line,
  RiCoupon3Line,
  RiCpuLine,
  RiDatabase2Line,
  RiDeleteBin6Line,
  RiDownload2Line,
  RiEmotionHappyLine,
  RiEqualizerLine,
  RiFileList3Line,
  RiFingerprintLine,
  RiFlashlightLine,
  RiFlowChart,
  RiGitBranchLine,
  RiGroupLine,
  RiHistoryLine,
  RiHome5Line,
  RiInbox2Line,
  RiKey2Line,
  RiLightbulbLine,
  RiListOrdered2,
  RiLoginBoxLine,
  RiMailLine,
  RiMegaphoneLine,
  RiNotification3Line,
  RiPriceTag3Line,
  RiPuzzle2Line,
  RiQuestionAnswerLine,
  RiRobot2Line,
  RiScreenshot2Line,
  RiSettings4Line,
  RiShieldCheckLine,
  RiShieldUserLine,
  RiSpam2Line,
  RiSparkling2Line,
  RiStackLine,
  RiTeamLine,
  RiTimeLine,
  RiTimerLine,
  RiUserLine,
  RiVideoLine,
  RiWebhookLine,
} from "@remixicon/react";

import type {
  DashboardNavItem,
  DashboardNavPanel,
  DashboardNavSection,
} from "@/components/application/dashboard/dashboard-sidebar";

/*
 * A page of the app: its address, its row in a sidebar, and the words it
 * shows about itself.
 */
export interface Page extends DashboardNavItem {
  href: string;
  description: string;
  /* Other addresses the page holds, such as the pages opened from one of its tabs. */
  also?: string[];
}

function page(key: string, label: string, icon: DashboardNavItem["icon"], href: string, description: string): Page {
  return { key, label, icon, href, description };
}

export const inboxViews = {
  mine: page("inbox-mine", "My inbox", RiInbox2Line, "/d/inbox/mine", "Conversations assigned to you."),
  unassigned: page(
    "inbox-unassigned",
    "Unassigned",
    RiQuestionAnswerLine,
    "/d/inbox/unassigned",
    "Conversations nobody has picked up yet.",
  ),
  all: page("inbox-all", "All", RiStackLine, "/d/inbox/all", "Every open conversation in the workspace."),
  mentions: page(
    "inbox-mentions",
    "Mentions",
    RiAtLine,
    "/d/inbox/mentions",
    "Conversations where a teammate mentioned you.",
  ),
  snoozed: page(
    "inbox-snoozed",
    "Snoozed",
    RiAlarmLine,
    "/d/inbox/snoozed",
    "Your conversations that sleep until their time comes.",
  ),
  spam: page("inbox-spam", "Spam", RiSpam2Line, "/d/inbox/spam", "Conversations marked as spam."),
  deleted: page("inbox-deleted", "Deleted", RiDeleteBin6Line, "/d/inbox/deleted", "Conversations in the trash."),
} as const;

export type InboxView = keyof typeof inboxViews;

export const workspacePages = {
  home: page(
    "home",
    "Home",
    RiHome5Line,
    "/d/home",
    "Who needs a person now, what Operator found and how the week is going.",
  ),
  notifications: page(
    "notifications",
    "Notifications",
    RiNotification3Line,
    "/d/notifications",
    "Replies, mentions and assignments that need you.",
  ),
  reports: page(
    "reports",
    "Reports",
    RiBarChart2Line,
    "/d/reports",
    "How fast the team answers, what gets resolved and what customers think.",
  ),
  agent: page(
    "agents",
    "Agents",
    RiSparkling2Line,
    "/d/agents",
    "Agents answer customers from your docs and hand over when they should.",
  ),
  workflows: page(
    "workflows",
    "Workflows",
    RiGitBranchLine,
    "/d/workflows",
    "Route conversations and decide when dimmi takes them.",
  ),
  procedures: page(
    "procedures",
    "Procedures",
    RiListOrdered2,
    "/d/procedures",
    "Step-by-step instructions dimmi follows for particular requests.",
  ),
  operator: {
    ...page(
      "operator",
      "Operator",
      RiRobot2Line,
      "/d/operator",
      "Your team's own agent: its routines, what it suggests and what it costs.",
    ),
    also: ["/d/routines"],
  },
  helpCenter: page(
    "help-center",
    "Help center",
    RiBookOpenLine,
    "/d/help-center",
    "Your help center: articles, collections and the review queue.",
  ),
  feedback: page(
    "feedback",
    "Feature requests",
    RiLightbulbLine,
    "/d/feedback",
    "Requests from customers and teammates, voted and grouped into your roadmap.",
  ),
  changelog: page(
    "changelog",
    "Changelog",
    RiHistoryLine,
    "/d/changelog",
    "Tell customers what shipped, by mail and in the messenger.",
  ),
  customers: page(
    "customers",
    "Customers",
    RiContactsBook3Line,
    "/d/customers",
    "Everyone who wrote in, with their conversations and companies.",
  ),
  broadcasts: page(
    "broadcasts",
    "Broadcasts",
    RiMegaphoneLine,
    "/d/broadcasts",
    "One-off messages to an audience, by email, in the messenger or inside your product.",
  ),
  series: page(
    "series",
    "Series",
    RiFlowChart,
    "/d/series",
    "Messages sent over days and weeks, each step waiting for what the customer does.",
  ),
} as const;

export const settingsLink = page("settings", "Settings", RiSettings4Line, "/d/settings", "");

export const settingsPages = {
  profile: page("settings-profile", "Profile", RiUserLine, "/d/settings/profile", "Your name, photo and email."),
  preferences: page(
    "settings-preferences",
    "Preferences",
    RiEqualizerLine,
    "/d/settings/preferences",
    "Time zone and theme: how dimmi looks for you.",
  ),
  notifications: page(
    "settings-notifications",
    "Notifications",
    RiNotification3Line,
    "/d/settings/notifications",
    "What reaches you, where, and when to stay quiet.",
  ),
  security: page(
    "settings-security",
    "Security & access",
    RiShieldUserLine,
    "/d/settings/security",
    "Password, two-factor authentication, sign-in methods and sessions.",
  ),
  tokens: page(
    "settings-tokens",
    "API tokens",
    RiKey2Line,
    "/d/settings/tokens",
    "Tokens for scripts, the CLI and coding agents.",
  ),
  "connected-apps": page(
    "settings-connected-apps",
    "Connected apps",
    RiRobot2Line,
    "/d/settings/connected-apps",
    "Apps and AI agents you let work in dimmi as you.",
  ),
  exports: page(
    "settings-exports",
    "Exports",
    RiDownload2Line,
    "/d/settings/exports",
    "The whole workspace as one file, and the lists you exported.",
  ),
  inboxes: page(
    "settings-inboxes",
    "Inboxes",
    RiInbox2Line,
    "/d/settings/inboxes",
    "Where conversations land and how they reopen.",
  ),
  tags: page("settings-tags", "Tags", RiPriceTag3Line, "/d/settings/tags", "Labels teammates put on conversations."),
  "saved-replies": page(
    "settings-saved-replies",
    "Saved replies",
    RiChatQuoteLine,
    "/d/settings/saved-replies",
    "Answers your team sends often, with variables and actions.",
  ),
  attributes: page(
    "settings-attributes",
    "Attributes",
    RiDatabase2Line,
    "/d/settings/attributes",
    "The fields your contacts and companies carry, and their types.",
  ),
  "office-hours": page(
    "settings-office-hours",
    "Office hours",
    RiTimeLine,
    "/d/settings/office-hours",
    "When your team is around to reply.",
  ),
  "conversation-safety": page(
    "settings-conversation-safety",
    "Conversation safety",
    RiShieldCheckLine,
    "/d/settings/conversation-safety",
    "Keep card numbers and other sensitive text out of conversations.",
  ),
  "conversation-ratings": page(
    "settings-conversation-ratings",
    "Conversation ratings",
    RiEmotionHappyLine,
    "/d/settings/conversation-ratings",
    "Ask customers how it went when a conversation closes.",
  ),
  messenger: page(
    "settings-messenger",
    "Messengers",
    RiChatSmile3Line,
    "/d/settings/messenger",
    "The chat on your site or in your app: its look, texts and install.",
  ),
  email: page(
    "settings-email",
    "Email",
    RiMailLine,
    "/d/settings/email",
    "Support addresses, sending domains and signatures.",
  ),
  integrations: page(
    "settings-integrations",
    "Integrations",
    RiPuzzle2Line,
    "/d/settings/integrations",
    "The tools your team already uses, connected once for every feature.",
  ),
  agent: page(
    "settings-agent",
    "dimmi agent",
    RiSparkling2Line,
    "/d/settings/agent",
    "How the agent answers customers, when it hands over and what it keeps private.",
  ),
  operator: page(
    "settings-operator",
    "Operator",
    RiRobot2Line,
    "/d/settings/operator",
    "Your team's own agent: what it may change, what it costs and what it knows.",
  ),
  actions: page(
    "settings-actions",
    "Actions",
    RiFlashlightLine,
    "/d/settings/actions",
    "What the agent can do in your own systems, such as looking up an order.",
  ),
  screenshots: page(
    "settings-screenshots",
    "Screenshots",
    RiScreenshot2Line,
    "/d/settings/screenshots",
    "Where Operator goes to take the pictures in your articles.",
  ),
  videos: page(
    "settings-videos",
    "Videos",
    RiVideoLine,
    "/d/settings/videos",
    "How the narrated videos in your articles sound and look.",
  ),
  "conversation-attributes": page(
    "settings-conversation-attributes",
    "Conversation attributes",
    RiPriceTag3Line,
    "/d/settings/conversation-attributes",
    "What your team and the AI note on every conversation, such as the issue type.",
  ),
  "ai-providers": page(
    "settings-ai-providers",
    "AI providers",
    RiCpuLine,
    "/d/settings/ai-providers",
    "The models the agent answers with.",
  ),
  "help-centers": page(
    "settings-help-centers",
    "Help centers",
    RiBookOpenLine,
    "/d/settings/help-centers",
    "Your public docs: address, branding and domain.",
  ),
  knowledge: page(
    "settings-knowledge",
    "Knowledge",
    RiDatabase2Line,
    "/d/settings/knowledge",
    "Sites, files and repositories dimmi learns from.",
  ),
  changelog: page(
    "settings-changelog",
    "Changelog",
    RiMegaphoneLine,
    "/d/settings/changelog",
    "Release notes on your help center and in subscribers' inboxes.",
  ),
  tickets: page(
    "settings-tickets",
    "Tickets",
    RiCoupon3Line,
    "/d/settings/tickets",
    "Ticket types, their fields and the states customers see.",
  ),
  sla: page(
    "settings-sla",
    "SLA policies",
    RiTimerLine,
    "/d/settings/sla",
    "Reply and resolution targets, when their clocks pause and what a breach changes.",
  ),
  feedback: page(
    "settings-feedback",
    "Feature requests",
    RiLightbulbLine,
    "/d/settings/feedback",
    "The feature requests portal, its boards and statuses.",
  ),
  webhooks: page(
    "settings-webhooks",
    "Webhooks",
    RiWebhookLine,
    "/d/settings/webhooks",
    "Events sent to your own endpoints.",
  ),
  identity: page(
    "settings-identity",
    "Identity verification",
    RiFingerprintLine,
    "/d/settings/identity",
    "Secrets that prove who a signed-in visitor is.",
  ),
  workspace: page(
    "settings-workspace",
    "Workspace",
    RiSettings4Line,
    "/d/settings/workspace",
    "The workspace's name, address, language and time zone.",
  ),
  members: page(
    "settings-members",
    "Members",
    RiGroupLine,
    "/d/settings/members",
    "Who is in the workspace, their roles and invitations.",
  ),
  teams: page(
    "settings-teams",
    "Teams",
    RiTeamLine,
    "/d/settings/teams",
    "Groups of teammates conversations can be assigned to.",
  ),
  roles: page(
    "settings-roles",
    "Roles",
    RiShieldUserLine,
    "/d/settings/roles",
    "What each person in the workspace may do.",
  ),
  "workspace-security": page(
    "settings-workspace-security",
    "Security",
    RiShieldCheckLine,
    "/d/settings/workspace-security",
    "Rules every member signs in under.",
  ),
  "single-sign-on": page(
    "settings-single-sign-on",
    "Single sign-on",
    RiLoginBoxLine,
    "/d/settings/single-sign-on",
    "Sign in through your company's identity provider.",
  ),
  usage: page(
    "settings-usage",
    "Usage",
    RiBarChartBoxLine,
    "/d/settings/usage",
    "What this month comes to so far, line by line.",
  ),
  billing: page(
    "settings-billing",
    "Billing",
    RiBankCardLine,
    "/d/settings/billing",
    "The card you pay with, your currency and invoice details.",
  ),
  "audit-log": page(
    "settings-audit-log",
    "Audit log",
    RiFileList3Line,
    "/d/settings/audit-log",
    "Who changed what in the workspace, and when.",
  ),
} as const;
export type SettingsSection = keyof typeof settingsPages;

/*
 * inboxLink is the sidebar's one way into the inbox. The inbox opens on
 * the view the person last looked at, and the list's title switches
 * between views, so the sidebar stays short however many views, teams
 * and teammates the workspace has.
 */
export const inboxLink = page("inbox", "Inbox", RiInbox2Line, "/d/inbox", "Every conversation, in the view you pick.");

/*
 * appSections lists the workspace's pages in the sidebar, the inbox
 * showing how many open conversations are assigned to the person. Who
 * sees which page is decided in page-access.ts.
 */
export function appSections(
  inboxBadge?: number,
  notificationBadge?: number,
  notifications?: DashboardNavPanel,
): DashboardNavSection[] {
  const unseen = notificationBadge && notificationBadge >= 100 ? "99+" : notificationBadge || undefined;
  return [
    {
      key: "you",
      items: [
        workspacePages.home,
        { ...workspacePages.notifications, href: undefined, badge: unseen, panel: notifications },
        { ...inboxLink, badge: inboxBadge || undefined },
        workspacePages.reports,
      ],
    },
    {
      key: "automation",
      label: "Automation",
      items: [workspacePages.agent, workspacePages.workflows, workspacePages.procedures, workspacePages.operator],
    },
    {
      key: "customers",
      label: "Customers",
      items: [workspacePages.customers, workspacePages.broadcasts, workspacePages.series],
    },
    {
      key: "knowledge",
      label: "Knowledge",
      items: [workspacePages.helpCenter, workspacePages.feedback, workspacePages.changelog],
    },
  ];
}

/*
 * settingsSections lists the settings pages in the sidebar, grouped as
 * the person thinks of them: their own account first, then the inbox and
 * its channels, AI, content, developers, and running the workspace. A
 * page is listed only once what it shows is real.
 */
export function settingsSections(options: { billing?: boolean } = {}): DashboardNavSection[] {
  const pages = settingsPages;
  const admin = [
    ...(options.billing ? [pages.usage, pages.billing] : []),
    pages.workspace,
    pages.members,
    pages.teams,
    pages.roles,
    pages["workspace-security"],
    pages["single-sign-on"],
    pages["audit-log"],
    pages.exports,
  ];

  return [
    { key: "back", items: [{ key: "back", label: "Back to inbox", icon: RiArrowLeftLine, href: "/d/inbox" }] },
    {
      key: "account",
      label: "Account",
      items: [
        pages.profile,
        pages.preferences,
        pages.notifications,
        pages.security,
        pages.tokens,
        pages["connected-apps"],
      ],
    },
    {
      key: "inbox",
      label: "Inbox",
      items: [
        pages.inboxes,
        pages.tags,
        pages["saved-replies"],
        pages.attributes,
        pages["conversation-attributes"],
        pages.tickets,
        pages.sla,
        pages["office-hours"],
        pages["conversation-safety"],
        pages["conversation-ratings"],
      ],
    },
    {
      key: "channels",
      label: "Channels",
      items: [pages.messenger, pages.email, pages.integrations],
    },
    { key: "ai", label: "AI", items: [pages.agent, pages.actions, pages["ai-providers"]] },
    {
      key: "content",
      label: "Content",
      items: [pages["help-centers"], pages.screenshots, pages.videos, pages.knowledge, pages.changelog, pages.feedback],
    },
    { key: "developers", label: "Developers", items: [pages.webhooks, pages.identity] },
    { key: "administration", label: "Administration", items: admin },
  ];
}

/*
 * pageAt returns the key of the page that holds the path, among every
 * page of the app, or "" for none.
 */
export function pageAt(path: string): string {
  const items = [...Object.values(workspacePages), inboxLink, ...Object.values(settingsPages)];

  return selectedKey([{ key: "pages", items }], [], path);
}

/*
 * selectedKey returns the key of the row whose page holds the path: the
 * row with the longest address the path starts with.
 */
export function selectedKey(sections: DashboardNavSection[], extra: DashboardNavItem[], path: string): string {
  let best = { key: "", length: -1 };

  for (const item of [...sections.flatMap((section) => section.items), ...extra]) {
    const href = item.href;
    if (!href) {
      continue;
    }
    const held = [href, ...((item as Partial<Page>).also ?? [])];
    const holds = held.some((address) => path === address || path.startsWith(`${address}/`));
    if (holds && href.length > best.length) {
      best = { key: item.key, length: href.length };
    }
  }

  return best.key;
}
