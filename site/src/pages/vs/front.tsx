/*
 * dimmi vs Front (`/vs/front`). Front prices by the seat, keeps more than
 * one channel for its $65 plan, and adds 20% to WhatsApp, so the page
 * leads with free seats, every channel on every plan, and AI included.
 */

import { CompareBars } from "../../pricing/comparison";
import { FREE_CONVERSATIONS } from "../../pricing/prices";
import { VsPage, type VsRow } from "../../vs/vs-page";

const ROWS: VsRow[] = [
  {
    label: "Seats",
    dimmi: { value: "Unlimited, free", note: "Bring in sales, success, and support" },
    rival: { value: "$25 to $105 a seat", note: "Starter stops at 10 seats" },
  },
  {
    label: "Channels",
    dimmi: { value: "Every channel, every plan", note: "Email, chat, WhatsApp, Instagram, Slack" },
    rival: { value: "One channel type on Starter", note: "Omnichannel from $65 a seat" },
  },
  {
    label: "WhatsApp",
    dimmi: { value: "No markup", note: "Meta bills you for messages directly" },
    rival: { value: "Meta's cost plus 20%", note: "Professional and Enterprise only" },
  },
  {
    label: "AI agent",
    dimmi: { value: "$0.06 to $0.10 a conversation", note: "Gets cheaper as your volume climbs" },
    rival: { value: "Autopilot, from $0.39", note: "A conversation, on top of seats" },
  },
  {
    label: "AI for teammates",
    dimmi: { value: "Operator, for everyone", note: "Drafts, summaries, and approved changes" },
    rival: { value: "Copilot, $20 a seat", note: "Included only on Enterprise" },
  },
  {
    label: "Automation",
    dimmi: { value: "Visual workflows", note: "On the free plan as well" },
    rival: { value: "10 or 20 rules", note: "Unlimited rules need Enterprise" },
  },
  {
    label: "SSO and roles",
    dimmi: { value: "Every workspace", note: "SAML, custom roles, and audit logs" },
    rival: { value: "SSO from $65 a seat", note: "Custom roles need Enterprise" },
  },
  {
    label: "Hosting",
    dimmi: { value: "Our cloud or your server", note: "MIT code on GitHub" },
    rival: { value: "Front's cloud", note: "Closed source" },
  },
];

const QUESTIONS = [
  {
    question: "Can our sales and success teams use dimmi too?",
    answer:
      "Yes, and they don't cost anything. Seats are free, so anyone who talks to customers can work from the same inbox. You pay for conversations, not for the people answering them.",
  },
  {
    question: "Do we need a bigger plan for chat and email together?",
    answer:
      "Not with dimmi. Every plan takes email, chat, WhatsApp, Instagram, Facebook Messenger, and Slack. Front's Starter covers one channel type, and mixing them starts on Professional at $65 a seat.",
  },
  {
    question: "Why does the WhatsApp fee matter?",
    answer:
      "Front passes on Meta's message charges and adds 20% on top. dimmi doesn't touch them: you add a card in Meta's WhatsApp Manager and Meta bills you directly.",
  },
  {
    question: "How does Autopilot compare with dimmi's AI agent?",
    answer:
      "Autopilot starts at $0.39 a conversation on top of seats. On dimmi, AI runs $0.06 to $0.10 a conversation, sticks to the playbooks you write, and acts in your systems once you approve.",
  },
  {
    question: "Do automations cost extra?",
    answer: `No. Build routing, follow-ups, and SLA alerts on a visual canvas on any plan, including the free tier with ${FREE_CONVERSATIONS} conversations a month.`,
  },
  {
    question: "What about teammates who only read threads?",
    answer:
      "There's no separate guest or light seat to manage. Finance, legal, or an engineer chasing one bug gets a full seat at no charge, with a role that limits what they can see and change.",
  },
  {
    question: "Will you help us move from Front?",
    answer:
      "Happily, and it's free. Drop us a note from this page, say you're on Front, and our team sets up the changeover with you.",
  },
];

export function VsFrontPage() {
  return (
    <VsPage
      rival="Front"
      title="Shared inboxes for the whole company, with no seat bill."
      lede="Front charges $25 to $105 a seat and keeps Starter to 10 seats and one channel type. On dimmi, everybody gets access, and email, chat, and social messages share one inbox from day one."
      checks={["Unlimited seats", "Every channel on every plan", "WhatsApp with no markup"]}
      table={{
        title: "Front and dimmi, plan for plan.",
        body: "Front grows with your seat count and saves its channels, rules, and roles for higher tiers. dimmi includes them all.",
        rows: ROWS,
        source: "Front prices from front.com/pricing, checked November 30, 2026, per seat a month, billed yearly.",
      }}
      cost={{
        title: "Price out a month on Front.",
        body: "Pick your conversation volume. Front is shown on Starter at $25 a seat, Professional at $65 past 10 seats, with Autopilot from $0.39 a conversation.",
        chart: <CompareBars only="Front" />,
      }}
      extras={{
        title: "Built for the work behind the reply.",
        body: "Front is great at shared email. dimmi adds AI that resolves requests and a help center your customers can use.",
        items: [
          {
            title: "Requests handled end to end",
            body: "Procedures walk the agent through a refund or plan change, and it checks with your team before acting.",
            shot: "procedure",
            alt: "A dimmi procedure for refunding a duplicate charge, with a step that calls the billing system",
          },
          {
            title: "A help center on your domain",
            body: "Publish articles your customers and the AI agent both read, so answers stay the same everywhere.",
            shot: "help-center",
            alt: "A dimmi help center on a custom domain with article collections and search",
          },
          {
            title: "Operator in every seat",
            body: "Teammates get catch-ups on long threads and drafted replies without anyone buying an add-on.",
            shot: "inbox-operator",
            alt: "Operator panel in the dimmi inbox summing up a long customer thread",
          },
        ],
      }}
      selfHost={{
        title: "Need the data in your own account?",
        body: "Run dimmi on a server you own. It's MIT licensed, every feature is on, and nobody bills you per seat.",
      }}
      move={{
        title: "Moving off Front costs you nothing.",
        body: "Tell us which inboxes and channels you run in Front and we'll plan the switch with your team, at no charge.",
        ask: "I need help moving from Front.",
        steps: [
          { title: "Open the chat", body: "Our agent asks which teams share Front and which channels they handle." },
          { title: "Sketch the setup", body: "We map your inboxes, rules, and templates to their dimmi versions." },
          {
            title: "Point your channels over",
            body: "Switch one team at a time while the rest keep working in Front.",
          },
        ],
      }}
      questions={QUESTIONS}
      related={[
        { href: "/vs/intercom", rival: "Intercom" },
        { href: "/vs/freshdesk", rival: "Freshdesk" },
        { href: "/vs/chatwoot", rival: "Chatwoot" },
      ]}
      closing="One shared inbox for every team, with no seat fees."
    />
  );
}
