/*
 * Every page the site prerenders. The prerender step only follows links
 * that appear here, so a link to a page that does not exist yet never
 * produces an empty HTML file.
 */
import type { ComponentType } from "react";
import { SDK_COUNT } from "./sdks";

export type PageType = "marketing" | "vs" | "alternatives" | "blog" | "self-host" | "tool" | "docs" | "api-reference";

export type PageRival = {
  name: string;
  checkedOn: string;
  source: string;
};

export type PageMeta = {
  type: PageType;
  keyword: string;
  answer: string;
  author: string;
  published: string;
  updated: string;
  status: "draft" | "published";
  reviewedBy: string;
  reviewedOn: string;
  batch?: string;
  rivals?: PageRival[];
  proof?: string[];
};

export type Route = {
  path: string;
  title: string;
  description: string;
  ogImage?: string;
  /** Loads the page's own chunk, so a visit downloads only the page it shows. */
  load: () => Promise<ComponentType>;
  meta?: PageMeta;
};

export const DEFAULT_TITLE = "dimmi: Open-source Intercom alternative for customer support";

export const routes: Route[] = [
  {
    path: "/",
    title: DEFAULT_TITLE,
    description:
      "Open-source (MIT) Intercom alternative: shared inbox, AI agents on your own model key, help center, and workflows. Free seats. Cloud or self-hosted.",
    ogImage: "/og/home.png",
    load: () => import("./pages/home").then((m) => m.HomePage),
  },
  {
    path: "/inbox",
    title: "Shared inbox with unlimited free seats | dimmi",
    description:
      "Web chat, email, Slack, WhatsApp, Instagram, and Facebook messages in one shared inbox beside customer history, with unlimited free seats.",
    ogImage: "/og/inbox.png",
    load: () => import("./pages/inbox").then((m) => m.InboxPage),
  },
  {
    path: "/agents",
    title: "AI support agents for every queue & brand | dimmi",
    description:
      "Run dedicated AI support agents for frontline, billing, docs, and brands. Replies cite your docs, transfer quietly, and cut AI fees with BYO keys.",
    ogImage: "/og/agents.png",
    load: () => import("./pages/agents").then((m) => m.AgentsPage),
  },
  {
    path: "/agent-studio",
    title: "Agent Studio: test & compare AI agents | dimmi",
    description:
      "Write agent guidance with @ chips, run multi-turn simulations, compare Draft against Live side by side, and roll back changes in one click.",
    ogImage: "/og/agent-studio.png",
    load: () => import("./pages/agent-studio").then((m) => m.AgentStudioPage),
  },
  {
    path: "/routines",
    title: "Operator Routines: scheduled doc sync & QA | dimmi",
    description:
      "Put Operator on a daily or weekly schedule to sync merged GitHub PRs to help articles, audit knowledge gaps, and review inline diffs.",
    ogImage: "/og/routines.png",
    load: () => import("./pages/routines").then((m) => m.RoutinesPage),
  },
  {
    path: "/workflows",
    title: "Support workflows, routing & SLAs | dimmi",
    description:
      "Build visual support workflows included on every plan. Trigger on events, branch on rules, open tickets, or call your own API.",
    ogImage: "/og/workflows.png",
    load: () => import("./pages/workflows").then((m) => m.WorkflowsPage),
  },
  {
    path: "/pricing",
    title: "Pricing: $19 a month for your whole team | dimmi",
    description:
      "$19 a month covers 300 conversations, unlimited seats, and every feature. Your first 100 conversations are free, and self-hosting is free under MIT.",
    ogImage: "/og/pricing.png",
    load: () => import("./pages/pricing").then((m) => m.PricingPage),
  },
  {
    path: "/self-host",
    title: "Self-hosted help desk and live chat, MIT licensed | dimmi",
    description:
      "Self-host dimmi on a $7 server. The same MIT code as dimmi Cloud, with the shared inbox, AI agents, help center, and workflows. You pay us $0.",
    ogImage: "/og/self-host.png",
    load: () => import("./pages/self-host").then((m) => m.SelfHostPage),
    meta: {
      type: "self-host",
      keyword: "self-hosted help desk",
      answer: "The self-hosted build runs the same MIT code as dimmi Cloud.",
      author: "frantz-kati",
      published: "2026-11-27",
      updated: "2026-11-27",
      status: "published",
      reviewedBy: "frantz-kati",
      reviewedOn: "2026-11-27",
      batch: "wave-1",
      proof: ["public/shots/inbox-light.webp"],
    },
  },
  {
    path: "/operator",
    title: "Operator: internal AI teammate for support | dimmi",
    description:
      "Operator sums up long chats, searches customer history, drafts replies, and proposes edits you can undo. Customers never see it.",
    ogImage: "/og/operator.png",
    load: () => import("./pages/operator").then((m) => m.OperatorPage),
  },
  {
    path: "/procedures",
    title: "Procedures: AI support policies with limits | dimmi",
    description:
      "Write how your team handles refunds, cancellations, and account changes. Agents follow every step, respect hard limits, and pause for approval.",
    ogImage: "/og/procedures.png",
    load: () => import("./pages/procedures").then((m) => m.ProceduresPage),
  },
  {
    path: "/tickets",
    title: "Support tickets, SLAs & outage trackers | dimmi",
    description:
      "Turn chats into tracked tickets with custom states, SLAs, outage trackers, and links to Linear, Jira, GitHub, and PagerDuty.",
    ogImage: "/og/tickets.png",
    load: () => import("./pages/tickets").then((m) => m.TicketsPage),
  },
  {
    path: "/reports",
    title: "Support reports, CSAT & agent metrics | dimmi",
    description:
      "Track volume, reply times, CSAT, and AI agent results by team or channel. Click any number to inspect the exact conversations behind it.",
    ogImage: "/og/reports.png",
    load: () => import("./pages/reports").then((m) => m.ReportsPage),
  },
  {
    path: "/help-center",
    title: "Help center for customers and AI agents | dimmi",
    description:
      "Publish help articles on your own domain. Customers get instant answers, and your support agents read from the same docs.",
    ogImage: "/og/help-center.png",
    load: () => import("./pages/help-center").then((m) => m.HelpCenterPage),
  },
  {
    path: "/broadcasts",
    title: "Customer broadcasts people can reply to | dimmi",
    description:
      "Send broadcasts and series by email, WhatsApp, chat, and Slack from your own domain. Every reply opens in your inbox.",
    ogImage: "/og/broadcasts.png",
    load: () => import("./pages/broadcasts").then((m) => m.BroadcastsPage),
  },
  {
    path: "/changelog",
    title: "Product changelog in app and by email | dimmi",
    description:
      "Publish product updates once and reach customers on your changelog, inside the messenger, and by email.",
    ogImage: "/og/changelog.png",
    load: () => import("./pages/changelog").then((m) => m.ChangelogPage),
  },
  {
    path: "/feedback",
    title: "Feature request boards & public roadmap | dimmi",
    description:
      "Collect customer votes on your help center, link live support chats, and email every voter the day you ship.",
    ogImage: "/og/feedback.png",
    load: () => import("./pages/feedback").then((m) => m.FeedbackPage),
  },
  {
    path: "/channels",
    title: "Support channels: chat, email, Slack & Meta | dimmi",
    description:
      "Connect live web messenger, verified support email, Slack Connect, WhatsApp Business, Instagram DMs, Facebook Messenger, and custom API channels.",
    ogImage: "/og/channels.png",
    load: () => import("./pages/channels/index").then((m) => m.ChannelsIndexPage),
  },
  {
    path: "/channels/messenger",
    title: "Web messenger: in-app chat, docs & updates | dimmi",
    description:
      "Embed live chat, help center search, and release notes with one script tag or 6 framework packages. Verified identity and AI agents included.",
    ogImage: "/og/channels-messenger.png",
    load: () => import("./pages/channels/messenger").then((m) => m.MessengerChannelPage),
  },
  {
    path: "/channels/email",
    title: "Shared email inbox for support@ teams | dimmi",
    description:
      "Forward support@, billing@, and security@ into one shared inbox with verified SPF/DKIM/DMARC domains, collision alerts, and AI support agents.",
    ogImage: "/og/channels-email.png",
    load: () => import("./pages/channels/email").then((m) => m.EmailChannelPage),
  },
  {
    path: "/channels/slack",
    title: "Slack Connect customer support inbox | dimmi",
    description:
      "Turn Slack Connect, community, and internal help desk channels into tracked support threads with two-way sync, SLAs, tickets, and Operator.",
    ogImage: "/og/channels-slack.png",
    load: () => import("./pages/channels/slack").then((m) => m.SlackChannelPage),
  },
  {
    path: "/channels/whatsapp",
    title: "WhatsApp Business shared inbox & templates | dimmi",
    description:
      "Connect official WhatsApp Business numbers via Meta, manage approved templates, track 24-hour windows, and answer with zero message markup.",
    ogImage: "/og/channels-whatsapp.png",
    load: () => import("./pages/channels/whatsapp").then((m) => m.WhatsAppChannelPage),
  },
  {
    path: "/channels/instagram",
    title: "Instagram DM shared inbox for support | dimmi",
    description:
      "Connect Instagram Business accounts via Meta OAuth, answer DMs and story replies beside order history, and automate returns with AI agents.",
    ogImage: "/og/channels-instagram.png",
    load: () => import("./pages/channels/instagram").then((m) => m.InstagramChannelPage),
  },
  {
    path: "/channels/facebook-messenger",
    title: "Facebook Messenger support inbox | dimmi",
    description:
      "Connect Facebook Pages via Meta OAuth, route multiple brands into dedicated inboxes, and answer Page messages beside email and WhatsApp.",
    ogImage: "/og/channels-facebook-messenger.png",
    load: () => import("./pages/channels/facebook-messenger").then((m) => m.FacebookMessengerChannelPage),
  },
  {
    path: "/channels/api",
    title: `Headless chat API, webhooks & ${SDK_COUNT} SDKs | dimmi`,
    description: `Build custom web or mobile chat on /widget/v1, sync backend threads over /api/v1, subscribe to signed webhooks, and use ${SDK_COUNT} typed SDKs and MCP.`,
    ogImage: "/og/channels-api.png",
    load: () => import("./pages/channels/api").then((m) => m.ApiChannelPage),
  },
  {
    path: "/vs/intercom",
    title: "dimmi vs Intercom: open-source Intercom alternative",
    description:
      "dimmi vs Intercom: free seats instead of $19 to $132 each, your own AI key instead of $0.99 per Fin outcome, and MIT code you can self-host for $0.",
    ogImage: "/og/vs-intercom.png",
    load: () => import("./pages/vs/intercom").then((m) => m.VsIntercomPage),
    meta: {
      type: "vs",
      status: "published",
      published: "2026-11-27",
      updated: "2026-11-27",
      author: "frantz-kati",
      reviewedBy: "frantz-kati",
      reviewedOn: "2026-11-27",
      keyword: "intercom alternative",
      answer: "dimmi puts every channel in one inbox, with an AI agent at $0.05 to $0.15 a conversation",
      proof: ["/shots/vs-byo-key-light.webp", "/shots/vs-reports-light.webp"],
      rivals: [{ name: "Intercom", checkedOn: "2026-11-27", source: "https://www.intercom.com/pricing" }],
    },
  },
  {
    path: "/vs",
    title: "Compare dimmi with Intercom, Zendesk, and more | dimmi",
    description:
      "Compare dimmi with Intercom, Zendesk, Chatwoot, and more: prices side by side, the features you'd pay extra for elsewhere, and free help moving over.",
    ogImage: "/og/vs.png",
    load: () => import("./pages/vs/index").then((m) => m.VsHubPage),
    meta: {
      type: "alternatives",
      status: "published",
      published: "2026-11-27",
      updated: "2026-11-27",
      author: "frantz-kati",
      reviewedBy: "frantz-kati",
      reviewedOn: "2026-11-27",
      keyword: "compare customer support platforms",
      answer: "Each comparison puts the prices side by side, shows what you get for them",
      proof: ["/shots/vs-byo-key-light.webp", "/shots/vs-sso-light.webp"],
    },
  },
  {
    path: "/vs/chatwoot",
    title: "dimmi vs Chatwoot: MIT self-hosted Chatwoot alternative",
    description:
      "dimmi vs Chatwoot: unlimited free seats, as many AI agents as you need with procedures you test first, and every feature free to run on your own server.",
    ogImage: "/og/vs-chatwoot.png",
    load: () => import("./pages/vs/chatwoot").then((m) => m.VsChatwootPage),
    meta: {
      type: "vs",
      status: "published",
      published: "2026-11-27",
      updated: "2026-11-27",
      author: "frantz-kati",
      reviewedBy: "frantz-kati",
      reviewedOn: "2026-11-27",
      keyword: "chatwoot alternative",
      answer: "dimmi gives every teammate a free seat and lets you build as many AI agents as you need.",
      proof: ["/shots/vs-sso-light.webp"],
      rivals: [{ name: "Chatwoot", checkedOn: "2026-11-27", source: "https://www.chatwoot.com/pricing" }],
    },
  },
  {
    path: "/vs/crisp",
    title: "dimmi vs Crisp: open-source Crisp alternative",
    description:
      "dimmi vs Crisp: unlimited free seats instead of plans capped at 4 to 20, tickets on every plan instead of only at $295, and AI priced per conversation.",
    ogImage: "/og/vs-crisp.png",
    load: () => import("./pages/vs/crisp").then((m) => m.VsCrispPage),
    meta: {
      type: "vs",
      status: "published",
      published: "2026-11-27",
      updated: "2026-11-27",
      author: "frantz-kati",
      reviewedBy: "frantz-kati",
      reviewedOn: "2026-11-27",
      keyword: "crisp alternative",
      answer: "Crisp limits seats on each plan and keeps ticketing for its $295 tier.",
      proof: ["/shots/vs-members-light.webp"],
      rivals: [{ name: "Crisp", checkedOn: "2026-11-27", source: "https://crisp.chat/en/pricing/" }],
    },
  },
  {
    path: "/vs/tawk-to",
    title: "dimmi vs tawk.to: open-source tawk.to alternative",
    description:
      "dimmi vs tawk.to: AI agents that follow your procedures and act in your own systems, every channel in one inbox, and open-source code you can host.",
    ogImage: "/og/vs-tawk-to.png",
    load: () => import("./pages/vs/tawk-to").then((m) => m.VsTawkToPage),
    meta: {
      type: "vs",
      status: "published",
      published: "2026-11-27",
      updated: "2026-11-27",
      author: "frantz-kati",
      reviewedBy: "frantz-kati",
      reviewedOn: "2026-11-27",
      keyword: "tawk.to alternative",
      answer: "tawk.to gives you free live chat and sells AI as an add-on.",
      proof: ["/shots/vs-byo-key-light.webp", "/shots/help-center-light.webp", "/shots/vs-changelog-light.webp"],
      rivals: [{ name: "Tawk.to", checkedOn: "2026-11-27", source: "https://www.tawk.to/pricing/" }],
    },
  },
  {
    path: "/vs/zendesk",
    title: "dimmi vs Zendesk: open-source Zendesk alternative",
    description:
      "dimmi vs Zendesk: free seats instead of $55 to $115 each, AI at $0.05 to $0.15 a conversation instead of $2 a resolution, and Operator included.",
    ogImage: "/og/vs-zendesk.png",
    load: () => import("./pages/vs/zendesk").then((m) => m.VsZendeskPage),
    meta: {
      type: "vs",
      status: "published",
      published: "2026-11-27",
      updated: "2026-11-27",
      author: "frantz-kati",
      reviewedBy: "frantz-kati",
      reviewedOn: "2026-11-27",
      keyword: "zendesk alternative",
      answer: "Zendesk charges $55 to $115 a seat, then $1.50 to $2 for each AI resolution.",
      proof: ["/shots/vs-sla-light.webp", "/shots/workflow-canvas-light.webp"],
      rivals: [{ name: "Zendesk", checkedOn: "2026-11-27", source: "https://www.zendesk.com/pricing/" }],
    },
  },
  {
    path: "/vs/help-scout",
    title: "dimmi vs Help Scout: open-source Help Scout alternative",
    description:
      "dimmi vs Help Scout: unlimited users and inboxes instead of $25 to $75 a user, and AI at $0.05 to $0.15 a conversation instead of $0.75 a resolution.",
    ogImage: "/og/vs-help-scout.png",
    load: () => import("./pages/vs/help-scout").then((m) => m.VsHelpScoutPage),
    meta: {
      type: "vs",
      status: "published",
      published: "2026-11-27",
      updated: "2026-11-27",
      author: "frantz-kati",
      reviewedBy: "frantz-kati",
      reviewedOn: "2026-11-27",
      keyword: "help scout alternative",
      answer: "Help Scout charges $25 to $75 a user, plus $0.75 each time Envoy resolves a chat.",
      proof: ["/shots/help-center-light.webp", "/shots/vs-inboxes-light.webp"],
      rivals: [{ name: "Help Scout", checkedOn: "2026-11-27", source: "https://www.helpscout.com/pricing/" }],
    },
  },
  {
    path: "/vs/front",
    title: "dimmi vs Front: open-source Front alternative",
    description:
      "dimmi vs Front: free seats instead of $25 to $105 each, every channel on every plan, WhatsApp with no 20% fee, and AI from $0.05 a conversation.",
    ogImage: "/og/vs-front.png",
    load: () => import("./pages/vs/front").then((m) => m.VsFrontPage),
    meta: {
      type: "vs",
      status: "published",
      published: "2026-11-27",
      updated: "2026-11-27",
      author: "frantz-kati",
      reviewedBy: "frantz-kati",
      reviewedOn: "2026-11-27",
      keyword: "front alternative",
      answer: "Front charges $25 to $105 a seat and keeps Starter to 10 seats and one channel type.",
      proof: ["/shots/channel-email-thread-light.webp", "/shots/inbox-light.webp"],
      rivals: [{ name: "Front", checkedOn: "2026-11-27", source: "https://front.com/pricing" }],
    },
  },
  {
    path: "/vs/freshdesk",
    title: "dimmi vs Freshdesk: open-source Freshdesk alternative",
    description:
      "dimmi vs Freshdesk: free seats instead of $19 to $89 each, AI per conversation instead of $49 session packs, and MCP actions and audit logs included.",
    ogImage: "/og/vs-freshdesk.png",
    load: () => import("./pages/vs/freshdesk").then((m) => m.VsFreshdeskPage),
    meta: {
      type: "vs",
      status: "published",
      published: "2026-11-27",
      updated: "2026-11-27",
      author: "frantz-kati",
      reviewedBy: "frantz-kati",
      reviewedOn: "2026-11-27",
      keyword: "freshdesk alternative",
      answer: "Freshdesk charges $19 to $89 a seat, then $49 for every 100 AI sessions past the first 500.",
      proof: ["/shots/procedure-hero-light.webp", "/shots/vs-sla-light.webp"],
      rivals: [{ name: "Freshdesk", checkedOn: "2026-11-27", source: "https://www.freshworks.com/freshdesk/pricing/" }],
    },
  },
  {
    path: "/support",
    title: "Support: chat, email, docs, and bug reports | dimmi",
    description:
      "Get help with dimmi by live chat, email, or GitHub. Find the right docs, report a bug or a security hole, and fix the Claude or ChatGPT plugin.",
    ogImage: "/og/support.png",
    load: () => import("./pages/support").then((m) => m.SupportPage),
  },
  {
    path: "/terms",
    title: "Terms of Service | dimmi",
    description:
      "dimmi Cloud Terms of Service, Product-Specific Terms, Acceptable Use Policy, and Self-Hosting Notice by Hivy Technologies Limited.",
    ogImage: "/og/terms.png",
    load: () => import("./pages/terms").then((m) => m.TermsPage),
  },
  {
    path: "/privacy",
    title: "Privacy Policy & Data Governance | dimmi",
    description:
      "dimmi Cloud Privacy Policy, End-User Notice, Cookie Notice, Subprocessor List, AI Transparency, Security Overview, and Global DPA.",
    ogImage: "/og/privacy.png",
    load: () => import("./pages/privacy").then((m) => m.PrivacyPage),
  },
];

const loaded = new Map<string, ComponentType>();

/**
 * The route's page once loadPage has fetched it. The browser loads the
 * first page before it hydrates, so the prerendered HTML always has its
 * page ready.
 */
export function loadedPage(route: Route | undefined): ComponentType | undefined {
  return route ? loaded.get(route.path) : undefined;
}

export async function loadPage(route: Route | undefined): Promise<ComponentType | undefined> {
  if (!route) {
    return undefined;
  }
  const page = loaded.get(route.path) ?? (await route.load());
  loaded.set(route.path, page);
  return page;
}

export function findRoute(path: string): Route | undefined {
  const clean = path.split(/[?#]/)[0].replace(/\/+$/, "") || "/";
  return routes.find((route) => route.path === clean);
}
