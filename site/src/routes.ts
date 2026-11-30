/*
 * Every page the site prerenders. The prerender step only follows links
 * that appear here, so a link to a page that does not exist yet never
 * produces an empty HTML file.
 */
import type { ComponentType } from "react";
import { AgentStudioPage } from "./pages/agent-studio";
import { AgentsPage } from "./pages/agents";
import { BroadcastsPage } from "./pages/broadcasts";
import { ChangelogPage } from "./pages/changelog";
import { ApiChannelPage } from "./pages/channels/api";
import { EmailChannelPage } from "./pages/channels/email";
import { FacebookMessengerChannelPage } from "./pages/channels/facebook-messenger";
import { ChannelsIndexPage } from "./pages/channels/index";
import { InstagramChannelPage } from "./pages/channels/instagram";
import { MessengerChannelPage } from "./pages/channels/messenger";
import { SlackChannelPage } from "./pages/channels/slack";
import { WhatsAppChannelPage } from "./pages/channels/whatsapp";
import { FeedbackPage } from "./pages/feedback";
import { HelpCenterPage } from "./pages/help-center";
import { HomePage } from "./pages/home";
import { InboxPage } from "./pages/inbox";
import { OperatorPage } from "./pages/operator";
import { PricingPage } from "./pages/pricing";
import { PrivacyPage } from "./pages/privacy";
import { ProceduresPage } from "./pages/procedures";
import { ReportsPage } from "./pages/reports";
import { RoutinesPage } from "./pages/routines";
import { SelfHostPage } from "./pages/self-host";
import { TermsPage } from "./pages/terms";
import { TicketsPage } from "./pages/tickets";
import { VsChatwootPage } from "./pages/vs/chatwoot";
import { VsFreshdeskPage } from "./pages/vs/freshdesk";
import { VsFrontPage } from "./pages/vs/front";
import { VsHubPage } from "./pages/vs/index";
import { VsIntercomPage } from "./pages/vs/intercom";
import { WorkflowsPage } from "./pages/workflows";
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
  page: ComponentType;
  meta?: PageMeta;
};

export const DEFAULT_TITLE = "dimmi: Open-source Intercom alternative for customer support";

export const routes: Route[] = [
  {
    path: "/",
    title: DEFAULT_TITLE,
    description:
      "Open-source (MIT) Intercom alternative: shared inbox, AI agents on your own model key, help center, and workflows. Free seats. Cloud or self-hosted.",
    page: HomePage,
  },
  {
    path: "/inbox",
    title: "Shared inbox with unlimited free seats | dimmi",
    description:
      "Web chat, email, Slack, WhatsApp, Instagram, and Facebook messages in one shared inbox beside customer history, with unlimited free seats.",
    page: InboxPage,
  },
  {
    path: "/agents",
    title: "AI support agents for every queue & brand | dimmi",
    description:
      "Run dedicated AI support agents for frontline, billing, docs, and brands. Replies cite your docs, transfer quietly, and cut AI fees with BYO keys.",
    page: AgentsPage,
  },
  {
    path: "/agent-studio",
    title: "Agent Studio: test & compare AI agents | dimmi",
    description:
      "Write agent guidance with @ chips, run multi-turn simulations, compare Draft against Live side by side, and roll back changes in one click.",
    page: AgentStudioPage,
  },
  {
    path: "/routines",
    title: "Operator Routines: scheduled doc sync & QA | dimmi",
    description:
      "Put Operator on a daily or weekly schedule to sync merged GitHub PRs to help articles, audit knowledge gaps, and review inline diffs.",
    page: RoutinesPage,
  },
  {
    path: "/workflows",
    title: "Support workflows, routing & SLAs | dimmi",
    description:
      "Build visual support workflows included on every plan. Trigger on events, branch on rules, open tickets, or call your own API.",
    page: WorkflowsPage,
  },
  {
    path: "/pricing",
    title: "Pricing: pay per conversation, not per seat | dimmi",
    description:
      "Unlimited free seats, 100 free conversations every month, and 50% to 83% off AI fees with your own model keys. Free to self-host under MIT.",
    page: PricingPage,
  },
  {
    path: "/self-host",
    title: "Self-hosted help desk and live chat, MIT licensed | dimmi",
    description:
      "Self-host dimmi on a $7 server. The same MIT code as dimmi Cloud, with the shared inbox, AI agents, help center, and workflows. You pay us $0.",
    page: SelfHostPage,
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
    page: OperatorPage,
  },
  {
    path: "/procedures",
    title: "Procedures: AI support policies with limits | dimmi",
    description:
      "Write how your team handles refunds, cancellations, and account changes. Agents follow every step, respect hard limits, and pause for approval.",
    page: ProceduresPage,
  },
  {
    path: "/tickets",
    title: "Support tickets, SLAs & outage trackers | dimmi",
    description:
      "Turn chats into tracked tickets with custom states, SLAs, outage trackers, and links to Linear, Jira, GitHub, and PagerDuty.",
    page: TicketsPage,
  },
  {
    path: "/reports",
    title: "Support reports, CSAT & agent metrics | dimmi",
    description:
      "Track volume, reply times, CSAT, and AI agent results by team or channel. Click any number to inspect the exact conversations behind it.",
    page: ReportsPage,
  },
  {
    path: "/help-center",
    title: "Help center for customers and AI agents | dimmi",
    description:
      "Publish help articles on your own domain. Customers get instant answers, and your support agents read from the same docs.",
    page: HelpCenterPage,
  },
  {
    path: "/broadcasts",
    title: "Customer broadcasts people can reply to | dimmi",
    description:
      "Send broadcasts and series by email, WhatsApp, chat, and Slack from your own domain. Every reply opens in your inbox.",
    page: BroadcastsPage,
  },
  {
    path: "/changelog",
    title: "Product changelog in app and by email | dimmi",
    description:
      "Publish product updates once and reach customers on your changelog, inside the messenger, and by email.",
    page: ChangelogPage,
  },
  {
    path: "/feedback",
    title: "Feature request boards & public roadmap | dimmi",
    description:
      "Collect customer votes on your help center, link live support chats, and email every voter the day you ship.",
    page: FeedbackPage,
  },
  {
    path: "/channels",
    title: "Support channels: chat, email, Slack & Meta | dimmi",
    description:
      "Connect live web messenger, verified support email, Slack Connect, WhatsApp Business, Instagram DMs, Facebook Messenger, and custom API channels.",
    page: ChannelsIndexPage,
  },
  {
    path: "/channels/messenger",
    title: "Web messenger: in-app chat, docs & updates | dimmi",
    description:
      "Embed live chat, help center search, and release notes with one script tag or 6 framework packages. Verified identity and AI agents included.",
    page: MessengerChannelPage,
  },
  {
    path: "/channels/email",
    title: "Shared email inbox for support@ teams | dimmi",
    description:
      "Forward support@, billing@, and security@ into one shared inbox with verified SPF/DKIM/DMARC domains, collision alerts, and AI support agents.",
    page: EmailChannelPage,
  },
  {
    path: "/channels/slack",
    title: "Slack Connect customer support inbox | dimmi",
    description:
      "Turn Slack Connect, community, and internal help desk channels into tracked support threads with two-way sync, SLAs, tickets, and Operator.",
    page: SlackChannelPage,
  },
  {
    path: "/channels/whatsapp",
    title: "WhatsApp Business shared inbox & templates | dimmi",
    description:
      "Connect official WhatsApp Business numbers via Meta, manage approved templates, track 24-hour windows, and answer with zero message markup.",
    page: WhatsAppChannelPage,
  },
  {
    path: "/channels/instagram",
    title: "Instagram DM shared inbox for support | dimmi",
    description:
      "Connect Instagram Business accounts via Meta OAuth, answer DMs and story replies beside order history, and automate returns with AI agents.",
    page: InstagramChannelPage,
  },
  {
    path: "/channels/facebook-messenger",
    title: "Facebook Messenger support inbox | dimmi",
    description:
      "Connect Facebook Pages via Meta OAuth, route multiple brands into dedicated inboxes, and answer Page messages beside email and WhatsApp.",
    page: FacebookMessengerChannelPage,
  },
  {
    path: "/channels/api",
    title: `Headless chat API, webhooks & ${SDK_COUNT} SDKs | dimmi`,
    description: `Build custom web or mobile chat on /widget/v1, sync backend threads over /api/v1, subscribe to signed webhooks, and use ${SDK_COUNT} typed SDKs and MCP.`,
    page: ApiChannelPage,
  },
  {
    path: "/vs",
    title: "Compare dimmi with Intercom, Zendesk, and more | dimmi",
    description:
      "Compare dimmi with Intercom, Zendesk, Chatwoot, and more: prices side by side, the features you'd pay extra for elsewhere, and free help moving over.",
    page: VsHubPage,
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
    path: "/vs/intercom",
    title: "dimmi vs Intercom: open-source Intercom alternative",
    description:
      "dimmi vs Intercom: free seats instead of $29 to $132 each, your own AI key instead of $0.99 per Fin outcome, and MIT code you can self-host for $0.",
    page: VsIntercomPage,
    meta: {
      type: "vs",
      status: "published",
      published: "2026-11-27",
      updated: "2026-11-27",
      author: "frantz-kati",
      reviewedBy: "frantz-kati",
      reviewedOn: "2026-11-27",
      keyword: "intercom alternative",
      answer: "dimmi puts every channel in one inbox, with an AI agent at $0.06 to $0.10 a conversation",
      proof: ["/shots/vs-byo-key-light.webp", "/shots/vs-reports-light.webp"],
      rivals: [{ name: "Intercom", checkedOn: "2026-11-27", source: "https://www.intercom.com/pricing" }],
    },
  },
  {
    path: "/vs/chatwoot",
    title: "dimmi vs Chatwoot: MIT self-hosted Chatwoot alternative",
    description:
      "dimmi vs Chatwoot: unlimited free seats, as many AI agents as you need with procedures you test first, and every feature free to run on your own server.",
    page: VsChatwootPage,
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
    path: "/vs/front",
    title: "dimmi vs Front: open-source Front alternative",
    description:
      "dimmi vs Front: free seats instead of $25 to $105 each, every channel on every plan, WhatsApp with no 20% fee, and AI from $0.06 a conversation.",
    page: VsFrontPage,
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
    page: VsFreshdeskPage,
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
    path: "/terms",
    title: "Terms of Service | dimmi",
    description:
      "dimmi Cloud Terms of Service, Product-Specific Terms, Acceptable Use Policy, and Self-Hosting Notice by Hivy Technologies Limited.",
    page: TermsPage,
  },
  {
    path: "/privacy",
    title: "Privacy Policy & Data Governance | dimmi",
    description:
      "dimmi Cloud Privacy Policy, End-User Notice, Cookie Notice, Subprocessor List, AI Transparency, Security Overview, and Global DPA.",
    page: PrivacyPage,
  },
];

export function findRoute(path: string): Route | undefined {
  const clean = path.split(/[?#]/)[0].replace(/\/+$/, "") || "/";
  return routes.find((route) => route.path === clean);
}
