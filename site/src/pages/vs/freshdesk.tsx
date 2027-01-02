/*
 * dimmi vs Freshdesk (`/vs/freshdesk`). Freshdesk prices by the seat and
 * sells AI in session packs, its copilot per seat, and MCP actions per
 * thousand, so the page leads with free seats and AI with no packs.
 */
import { CompareBars } from "../../pricing/comparison";
import { VsPage, type VsRow } from "../../vs/vs-page";

const ROWS: VsRow[] = [
  {
    label: "Seats",
    dimmi: { value: "Unlimited, free", note: "Add part-timers and specialists freely" },
    rival: { value: "$19 to $89 a seat", note: "Billed yearly" },
  },
  {
    label: "AI agent",
    dimmi: { value: "$0.05 to $0.15 a conversation", note: "Billed only for what you use" },
    rival: { value: "$49 per 100 sessions", note: "After the first 500 included" },
  },
  {
    label: "AI for teammates",
    dimmi: { value: "Operator, included", note: "Summaries, drafts, and setting changes" },
    rival: { value: "Freddy Copilot, $29 a seat", note: "Pro and Enterprise only" },
  },
  {
    label: "MCP actions",
    dimmi: { value: "Included", note: "Your API or MCP server, with approval" },
    rival: { value: "$15 per 1,000 actions", note: "On every plan" },
  },
  {
    label: "SLA policies",
    dimmi: { value: "Every workspace", note: "With business hours" },
    rival: { value: "Several on Pro", note: "$55 a seat" },
  },
  {
    label: "Multilingual help center",
    dimmi: { value: "Every workspace", note: "Flags translations that fall behind" },
    rival: { value: "Pro, $55 a seat", note: "Not on Growth" },
  },
  {
    label: "Audit logs",
    dimmi: { value: "Every workspace", note: "Kept 365 days on Cloud" },
    rival: { value: "Enterprise, $89 a seat", note: "With sandbox and IP lists" },
  },
  {
    label: "Hosting",
    dimmi: { value: "Our cloud or your server", note: "Licensed under MIT" },
    rival: { value: "Freshworks' cloud", note: "Closed source" },
  },
];

const QUESTIONS = [
  {
    question: "How do Freddy AI sessions work out against dimmi?",
    answer:
      "Freshdesk bundles 500 AI sessions, then sells packs of 100 for $49, roughly 49 cents each. dimmi bills $0.05 to $0.15 per AI conversation as it happens, with no packs, and less again with your own model key.",
  },
  {
    question: "What do MCP actions cost on dimmi?",
    answer:
      "No add-on fee. Plug in your API or an MCP server, and the AI agent and Operator call its tools mid-conversation. Freshdesk meters this at $15 per 1,000 MCP actions.",
  },
  {
    question: "Is Operator like Freddy Copilot?",
    answer:
      "Both help teammates mid-conversation. Operator also answers questions about your workspace and proposes setting changes you approve. It's in every seat, where Copilot is $29 a seat on Pro or Enterprise.",
  },
  {
    question: "Do we need Pro for SLAs and translations?",
    answer:
      "On Freshdesk, multiple SLA policies and a multilingual help desk start on Pro at $55 a seat. On dimmi both come with every workspace, including the free one.",
  },
  {
    question: "What happens to day passes for occasional agents?",
    answer:
      "You won't need them. Freshdesk sells day passes from $2 to $12 for people who help now and then. On dimmi those people get a permanent seat for free, with a role that fits what they do.",
  },
  {
    question: "Does dimmi do customer portals like Freshdesk?",
    answer:
      "Customers follow their tickets right in the messenger, see each update as it happens, and reply in the same thread.",
  },
  {
    question: "Where do audit logs sit on each plan?",
    answer:
      "Freshdesk keeps audit logs for Enterprise at $89 a seat, alongside its sandbox and IP allowlists. Every dimmi workspace records who changed what, and dimmi Cloud keeps that history for 365 days, so a small team gets the same trail a large one does.",
  },
  {
    question: "Can we keep everything on our own infrastructure?",
    answer:
      "You can. dimmi's MIT code runs on your own server with every feature switched on, and we don't charge for it.",
  },
  {
    question: "Will you help us leave Freshdesk?",
    answer: "Yes, for free. Ping us from this page, mention Freshdesk, and we'll work through the move with your team.",
  },
];

export function VsFreshdeskPage() {
  return (
    <VsPage
      rival="Freshdesk"
      title="Every help desk feature, and AI without session packs."
      lede="Freshdesk charges $19 to $89 a seat, then $49 for every 100 AI sessions past the first 500. dimmi charges nothing for seats and bills AI by the conversation, with nothing to prepay."
      checks={["Unlimited seats", "No AI session packs", "Audit logs on every plan"]}
      table={{
        title: "How Freshdesk and dimmi line up.",
        body: "Freshdesk sells seats, then AI sessions, copilot seats, and MCP actions on top. dimmi is $19 a month for the whole team, then one price per conversation.",
        rows: ROWS,
        source:
          "Freshdesk prices from freshworks.com/freshdesk/pricing, checked November 30, 2026, per seat a month, billed yearly.",
      }}
      cost={{
        title: "Compare a month on Freshdesk Growth.",
        body: "Set a monthly volume. Freshdesk is shown on Growth at $19 a seat, with Freddy AI Agent at $49 for each 100 sessions once the included 500 run out.",
        chart: <CompareBars only="Freshdesk" />,
      }}
      extras={{
        title: "Less to buy, more that works.",
        body: "Freshdesk splits AI across add-ons. In dimmi, the agent, Operator, and actions come together.",
        items: [
          {
            title: "Actions without a meter",
            body: "Let the agent look up orders and issue refunds through your systems, with no per-action fee.",
            shot: "procedure",
            alt: "A dimmi procedure for refunding a duplicate charge, with a step that calls the billing system",
          },
          {
            title: "Try it before customers do",
            body: "Run each procedure against sample conversations and fix the steps that slip before you switch it on.",
            shot: "procedure-simulations",
            alt: "Simulation results for a dimmi procedure, with passing and failing test chats",
          },
          {
            title: "Reports that open up",
            body: "Click any number to see the conversations behind it, from slow first replies to missed SLAs.",
            shot: "vs-reports",
            alt: "dimmi reports overview with first response time, resolution time, and conversation volume",
          },
        ],
      }}
      selfHost={{
        title: "Prefer to keep it in-house?",
        body: "dimmi's source is public under MIT. Host it yourself with every feature included and no seat count to track.",
      }}
      move={{
        title: "Free help getting off Freshdesk.",
        body: "Walk us through your ticket fields, groups, and customer portal, and we'll map the move with your team, free of charge.",
        ask: "I need help moving from Freshdesk.",
        steps: [
          {
            title: "Start a conversation",
            body: "Our agent asks about your plan, groups, and the automations you use.",
          },
          {
            title: "Match it up",
            body: "Ticket fields, groups, and solution articles each land in their dimmi equivalent.",
          },
          {
            title: "Switch when you're set",
            body: "Leave Freshdesk running during the changeover, and point channels at dimmi once your team is comfortable.",
          },
        ],
      }}
      questions={QUESTIONS}
      related={[
        { href: "/vs/front", rival: "Front" },
        { href: "/vs/intercom", rival: "Intercom" },
        { href: "/vs/chatwoot", rival: "Chatwoot" },
      ]}
      closing="Seats for everyone, and no AI packs to prepay."
    />
  );
}
