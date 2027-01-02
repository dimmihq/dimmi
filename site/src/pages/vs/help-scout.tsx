/*
 * dimmi vs Help Scout (`/vs/help-scout`). Help Scout charges per user,
 * caps users and inboxes by plan, and bills its AI agent per resolution,
 * so the page leads with unlimited users and inboxes and cheaper AI.
 */

import { CompareBars } from "../../pricing/comparison";
import { FREE_CONVERSATIONS, MONTHLY_FEE } from "../../pricing/prices";
import { VsPage, type VsRow } from "../../vs/vs-page";

const ROWS: VsRow[] = [
  {
    label: "Users",
    dimmi: { value: "Unlimited, free", note: "No cap on any plan" },
    rival: { value: "$25 to $75 a user", note: "Capped at 25 or 50 below Pro" },
  },
  {
    label: "Free to start",
    dimmi: {
      value: `First ${FREE_CONVERSATIONS} conversations`,
      note: `Then $${MONTHLY_FEE} a month, unlimited users`,
    },
    rival: { value: "Free plan: 5 users, 1 inbox", note: "And 1 Docs site" },
  },
  {
    label: "Inboxes",
    dimmi: { value: "As many as you need", note: "No charge for another one" },
    rival: { value: "2 on Standard, 5 on Plus", note: "$10 a month for each extra" },
  },
  {
    label: "AI agent",
    dimmi: { value: "$0.05 to $0.15 a conversation", note: "Lower again with your own model key" },
    rival: { value: "Envoy, $0.75 a resolution", note: "Billed monthly on top of users" },
  },
  {
    label: "Round robin",
    dimmi: { value: "Every workspace", note: "With business hours, from day one" },
    rival: { value: "Plus, $45 a user", note: "Not on Standard" },
  },
  {
    label: "SSO",
    dimmi: { value: "Every workspace", note: "SAML, with audit logs" },
    rival: { value: "Pro, $75 a user", note: "Minimum of 10 users" },
  },
  {
    label: "Hosting",
    dimmi: { value: "Our cloud or your server", note: "MIT, with nothing held back" },
    rival: { value: "Help Scout's cloud", note: "Closed source" },
  },
];

const QUESTIONS = [
  {
    question: "What does Envoy cost next to dimmi's agent?",
    answer:
      "Envoy is $0.75 for each conversation it resolves, billed on top of your users. dimmi's AI agent costs $0.05 to $0.15 a conversation, whether it resolves it or hands it over, and less with your own key.",
  },
  {
    question: "What happens when we grow past 25 users?",
    answer:
      "On Help Scout, Standard stops at 25 users, so you move to Plus at $45 a user. On dimmi, users are unlimited on every plan, so growing the team never changes the plan you're on.",
  },
  {
    question: "Do we pay for more inboxes?",
    answer:
      "Not here. Make an inbox for support, billing, and each brand at no extra cost. Help Scout includes 2 on Standard and 5 on Plus, then charges $10 a month for each one.",
  },
  {
    question: "Is SSO really on every plan?",
    answer:
      "Yes. SAML sign-in and audit logs come with every dimmi workspace, including the free one. Help Scout includes SSO on Pro, which starts at 10 users and $75 each.",
  },
  {
    question: "Can we keep handling email the way we do now?",
    answer:
      "Yes. Forward your support address to dimmi or connect your domain, and replies go out from your own address with each teammate's signature. Chat, WhatsApp, and Instagram land in the same inbox.",
  },
  {
    question: "Is there something like Docs?",
    answer:
      "There is. Publish a help center on your own domain. The AI agent answers from the same articles, and you'll see when a translated article falls behind the original.",
  },
  {
    question: "Can the AI do more than answer from our docs?",
    answer:
      "It can. Hook up your API or an MCP server, and the agent will check an order's status or issue a refund, pausing for a teammate's okay before anything it can't reverse.",
  },
  {
    question: "Can you help us switch from Help Scout?",
    answer:
      "We'd be glad to, at no cost. Write to us from this page, mention Help Scout, and we'll sort out the move together.",
  },
];

export function VsHelpScoutPage() {
  return (
    <VsPage
      rival="Help Scout"
      title="A friendly shared inbox, without paying for every user."
      lede="Help Scout charges $25 to $75 a user, plus $0.75 each time Envoy resolves a chat. With dimmi, every user is free, and each AI conversation costs $0.05 to $0.15."
      checks={["Unlimited users", "Unlimited inboxes", "AI for cents a chat"]}
      table={{
        title: "Help Scout and dimmi, side by side.",
        body: "Help Scout caps users and inboxes by plan and saves round robin and SSO for its higher tiers. dimmi has no caps.",
        rows: ROWS,
        source:
          "Help Scout prices from helpscout.com/pricing, checked November 30, 2026, per user a month, billed yearly.",
      }}
      cost={{
        title: "See the gap at your volume.",
        body: "Choose a monthly volume. Help Scout is priced on Standard, $25 a user or $45 past 25 users, with $0.75 added for each Envoy resolution.",
        chart: <CompareBars only="Help Scout" />,
      }}
      extras={{
        title: "What you get on top of the inbox.",
        body: "Help Scout keeps support simple. dimmi keeps that simplicity and adds AI that does the legwork.",
        items: [
          {
            title: "Refunds without the busywork",
            body: "The agent checks the order in your billing system and a teammate approves the refund with one click.",
            shot: "procedure",
            alt: "A dimmi procedure for refunding a duplicate charge, with a step that calls the billing system",
          },
          {
            title: "Help articles that keep up",
            body: "When your engineers merge a change, a routine drafts the article update for you to review.",
            shot: "routine-pr-diff",
            alt: "A dimmi routine suggesting a help center edit from a merged pull request",
          },
          {
            title: "A teammate made of AI",
            body: "Operator catches you up on a thread, drafts the reply, and suggests tidy-ups to your settings.",
            shot: "inbox-operator",
            alt: "Operator panel in the dimmi inbox summing up a long customer thread",
          },
        ],
      }}
      selfHost={{
        title: "Want it on hardware you control?",
        body: "Every feature of dimmi runs on a server you pick, under the MIT license, at no charge from us.",
      }}
      move={{
        title: "Switching from Help Scout is free.",
        body: "Tell us which mailboxes and Docs sites you run and we'll plan the move with you, one inbox at a time.",
        ask: "I need help moving from Help Scout.",
        steps: [
          { title: "Message us", body: "Our agent asks how many mailboxes, users, and Docs sites you have." },
          { title: "Line things up", body: "We set out where each mailbox, saved reply, and article lands in dimmi." },
          { title: "Move inbox by inbox", body: "Forward one mailbox at a time, so nothing gets lost in the switch." },
        ],
      }}
      questions={QUESTIONS}
      related={[
        { href: "/vs/zendesk", rival: "Zendesk" },
        { href: "/vs/intercom", rival: "Intercom" },
        { href: "/vs/chatwoot", rival: "Chatwoot" },
      ]}
      closing="Bring every user and every inbox, and pay cents for AI."
    />
  );
}
