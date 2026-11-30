/*
 * dimmi vs Crisp (`/vs/crisp`). Crisp sells flat plans with a seat limit,
 * a fixed AI budget, and ticketing only on its top plan, so the page leads
 * with seats, tickets, and AI priced by the conversation.
 */
import { bill, FREE_CONVERSATIONS } from "../../pricing/prices";
import { CostBars, type CostOption } from "../../vs/cost-bars";
import { VsPage, type VsRow } from "../../vs/vs-page";

/* Crisp Essentials: the plan with workflows and a knowledge base, 10 seats included. */
const ESSENTIALS = 95;
const INCLUDED_SEATS = 10;
const EXTRA_SEAT = 10;
const CONVERSATIONS = 2000;
const ours = bill({ conversations: CONVERSATIONS, aiShare: 0, operator: 0, ownModel: false }).total;

const TEAMS: CostOption[] = [5, 10, 25, 50].map((seats) => ({
  label: String(seats),
  caption: `${seats} teammates answering ${CONVERSATIONS.toLocaleString("en-US")} conversations a month`,
  dimmi: ours,
  rival: ESSENTIALS + Math.max(0, seats - INCLUDED_SEATS) * EXTRA_SEAT,
}));

const ROWS: VsRow[] = [
  {
    label: "Seats",
    dimmi: { value: "Unlimited, free", note: "On every plan, including the free one" },
    rival: { value: "4, 10, or 20 by plan", note: "$10 a month for each extra seat" },
  },
  {
    label: "How you pay",
    dimmi: { value: "Per conversation", note: `The first ${FREE_CONVERSATIONS} each month are free` },
    rival: { value: "$45 to $295 a month", note: "One flat price per workspace" },
  },
  {
    label: "AI answers",
    dimmi: { value: "$0.06 to $0.10 a conversation", note: "Falls as volume grows, lower with your own key" },
    rival: { value: "$5 to $75 of credits", note: "A fixed monthly budget by plan" },
  },
  {
    label: "Ticketing",
    dimmi: { value: "Every workspace", note: "Your own ticket types and states" },
    rival: { value: "Plus, $295 a month", note: "Not on Mini or Essentials" },
  },
  {
    label: "Workflows and help center",
    dimmi: { value: "Every workspace", note: "The free plan too" },
    rival: { value: "Essentials, $95 a month", note: "Not on Free or Mini" },
  },
  {
    label: "WhatsApp and Instagram",
    dimmi: { value: "Every workspace", note: "In the same inbox as chat and email" },
    rival: { value: "Essentials, $95 a month", note: "Part of the omnichannel inbox" },
  },
  {
    label: "Hosting",
    dimmi: { value: "Our cloud or your server", note: "Open source under MIT" },
    rival: { value: "Crisp's cloud", note: "Closed source" },
  },
];

const QUESTIONS = [
  {
    question: "What happens when my team outgrows a Crisp plan?",
    answer:
      "On Crisp, you pay $10 a month for every seat past the plan's limit, or move up a plan. On dimmi, seats are free on every plan, so a new hire never changes the bill.",
  },
  {
    question: "Isn't a flat monthly price easier to budget?",
    answer:
      "It can be, if your team and your AI use stay small. Crisp's flat price comes with a fixed AI budget of $5 to $75 a month. dimmi charges per conversation, with the first 100 free, and you can cap your monthly spend.",
  },
  {
    question: "Do I need a higher plan for tickets?",
    answer:
      "Not on dimmi. Every workspace can turn a conversation into a ticket with its own type, state, and owner, and link it to the engineering issue behind it. Crisp includes ticketing on Plus, at $295 a month.",
  },
  {
    question: "Can the AI do more than answer questions?",
    answer:
      "Yes. Once it's linked to your billing or order system, through your API or an MCP server, it can check an order or refund a charge. Changes only go through after the customer or someone on your team says yes.",
  },
  {
    question: "How do the free plans compare?",
    answer: `Crisp's free plan has 2 seats and no AI credits. dimmi's free tier covers ${FREE_CONVERSATIONS} conversations a month with unlimited seats, the AI agent, tickets, and workflows, and it doesn't ask for a card.`,
  },
  {
    question: "Can I keep my data on my own server?",
    answer:
      "Yes. dimmi is MIT licensed, so you can run the same product on a server you control, with every feature turned on and nothing to pay us.",
  },
  {
    question: "Will you help me move from Crisp?",
    answer:
      "Yes, for free. Open the chat on this page, tell the agent which Crisp plan you're on, and we'll work out the switch together.",
  },
];

export function VsCrispPage() {
  return (
    <VsPage
      rival="Crisp"
      title="Bring your whole team, with tickets and AI on every plan."
      lede="Crisp limits seats on each plan and keeps ticketing for its $295 tier. dimmi gives every teammate a seat, puts tickets in every workspace, and prices AI by the conversation."
      checks={["Unlimited seats", "Tickets on every plan", "No AI credit caps"]}
      table={{
        title: "What you get on each.",
        body: "Crisp sells flat plans with a seat limit and a fixed AI budget. Here's how those line up against dimmi.",
        rows: ROWS,
        source: "Crisp prices from crisp.chat/en/pricing, checked November 30, 2026, a month per workspace.",
      }}
      cost={{
        title: "Grow the team without hitting a seat limit.",
        body: "Crisp Essentials includes 10 seats, then $10 for each extra. We count 2,000 conversations a month answered by your team.",
        chart: <CostBars rival="Crisp" label="Seats" options={TEAMS} start={2} />,
      }}
      extras={{
        title: "More than a chat widget.",
        body: "Crisp makes a good chat tool. dimmi adds AI that works inside your own systems and an assistant for your team.",
        items: [
          {
            title: "AI that issues the refund",
            body: "Hook the agent up to your billing system. It checks the order, and a teammate approves the refund in one click.",
            shot: "procedure",
            alt: "A dimmi procedure for refunding a duplicate charge, with a step that calls the billing system",
          },
          {
            title: "Operator beside every thread",
            body: "Ask for the short version of a long thread, a draft reply, or a change to your settings that you approve.",
            shot: "inbox-operator",
            alt: "Operator panel in the dimmi inbox summing up a long customer thread",
          },
          {
            title: "A separate AI agent per brand",
            body: "Run one agent for each product or region, each with its own articles, voice, and rules for handing off.",
            shot: "agent-studio-compare",
            alt: "dimmi agent studio comparing a draft agent's answers against the live agent",
          },
        ],
      }}
      selfHost={{
        title: "Want your conversations on your own machine?",
        body: "Crisp only runs in its own cloud. dimmi's MIT code runs anywhere you can rent a small server.",
      }}
      move={{
        title: "Moving off Crisp? We'll help you do it, free.",
        body: "Tell us how your team uses Crisp and we'll plan the move with you, from your chat widget to your help articles.",
        ask: "I need help moving from Crisp.",
        steps: [
          { title: "Start a chat", body: "Our agent asks which Crisp plan you're on and what you rely on most." },
          { title: "Map the move", body: "We line up your inboxes, teammates, and help articles with you." },
          { title: "Swap the widget", body: "Run both side by side for a while, then put dimmi's chat on your site." },
        ],
      }}
      questions={QUESTIONS}
      related={[
        { href: "/vs/intercom", rival: "Intercom" },
        { href: "/vs/chatwoot", rival: "Chatwoot" },
        { href: "/vs/tawk-to", rival: "tawk.to" },
      ]}
      closing="Give everyone a seat and keep tickets on every plan."
    />
  );
}
