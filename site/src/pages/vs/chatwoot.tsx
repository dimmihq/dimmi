/*
 * dimmi vs Chatwoot (`/vs/chatwoot`). Both are open source, so the page
 * leads with what dimmi does that Chatwoot doesn't: unlimited seats, as
 * many AI agents as you need, procedures the AI follows, Operator, and a smaller, cheaper
 * server to run it on. Written for buyers, so no stack talk.
 */
import { bill, INCLUDED_CONVERSATIONS, MONTHLY_FEE } from "../../pricing/prices";
import { SERVERS } from "../../pricing/servers";
import { CostBars, type CostOption } from "../../vs/cost-bars";
import { VsPage, type VsRow } from "../../vs/vs-page";

/* Chatwoot Cloud's Business plan: the one with teams and automation rules. */
const BUSINESS = 39;
const CONVERSATIONS = 2000;
/*
 * Self-hosting on the same host, DigitalOcean: the smallest droplet runs
 * dimmi, and Chatwoot's stated 4 GB minimum is the $24 one.
 */
const OUR_SERVER = Number(SERVERS[0].price.replace("$", ""));
const THEIR_SERVER = 24;
const SERVER_SAVING = Math.round((1 - OUR_SERVER / THEIR_SERVER) * 100);

const ours = bill({ conversations: CONVERSATIONS, aiShare: 0, operator: 0, ownModel: false }).total;

const TEAMS: CostOption[] = [5, 10, 25, 50].map((seats) => ({
  label: String(seats),
  caption: `${seats} teammates answering ${CONVERSATIONS.toLocaleString("en-US")} conversations a month`,
  dimmi: ours,
  rival: seats * BUSINESS,
}));

const ROWS: VsRow[] = [
  {
    label: "Seats",
    dimmi: { value: "Unlimited, free", note: "Every teammate gets one" },
    rival: { value: "$19 to $99 a seat", note: "Free plan stops at 2 seats" },
  },
  {
    label: "AI agents",
    dimmi: { value: "As many as you need", note: "One per queue, brand, or language" },
    rival: { value: "Captain, paid in credits", note: "300 to 800 credits by plan" },
  },
  {
    label: "AI procedures",
    dimmi: { value: "Plain-English playbooks", note: "Tested in simulations before they go live" },
    rival: { value: "Captain scenarios", note: "Steps the AI follows per case" },
  },
  {
    label: "Actions",
    dimmi: { value: "Your API or MCP server", note: "Refunds and orders, with your approval" },
    rival: { value: "Custom API tools", note: "MCP tools can only read data" },
  },
  {
    label: "AI for teammates",
    dimmi: { value: "Operator", note: "Runs your actions once you approve them" },
    rival: { value: "Copilot", note: "Suggests what to say in a chat" },
  },
  {
    label: "Docs that stay current",
    dimmi: { value: "Routines", note: "Drafts help center edits from merged pull requests" },
    rival: { value: "Content gap", note: "Lists questions your docs miss" },
  },
  {
    label: "Running it yourself",
    dimmi: { value: `About ${SERVERS[0].price} a month`, note: `${SERVER_SAVING}% less on the same host` },
    rival: { value: `About $${THEIR_SERVER} a month`, note: "Needs a server 4 times the size" },
  },
  {
    label: "Your own AI key",
    dimmi: { value: "Cloud and your server", note: "Your provider bills you for tokens" },
    rival: { value: "Premium on your server", note: "$19 a seat" },
  },
  {
    label: "SSO and audit logs",
    dimmi: { value: "Free everywhere", note: "Cloud or your own server" },
    rival: { value: "Enterprise, $99 a seat", note: "Cloud or your own server" },
  },
  {
    label: "Feedback and changelog",
    dimmi: { value: "Built in", note: "Voters hear back when you ship" },
    rival: { value: "No voting boards", note: "Needs a separate tool" },
  },
];

const QUESTIONS = [
  {
    question: "What does unlimited seats mean?",
    answer:
      "Every teammate gets a seat at no cost, so engineers and founders can join without changing the bill. AI agents are unlimited too: give billing, onboarding, and each brand its own agent.",
  },
  {
    question: "How is a procedure different from a prompt?",
    answer:
      "A procedure is your team's playbook in plain English, like how to refund a duplicate charge. The agent checks your rules, calls your API, and asks a teammate before anything it can't undo. You can run it against test chats before it goes live.",
  },
  {
    question: "Can the AI do things, like issue a refund?",
    answer:
      "Yes. Connect your API or an MCP server, and the agent or Operator can look up orders, refund a charge, or change a plan. Anything that changes data waits for the customer to confirm or a teammate to approve.",
  },
  {
    question: "Why is dimmi so cheap to run yourself?",
    answer: `We built it to be light, so a small team runs it on the smallest server most hosts sell, about ${SERVERS[0].price} a month. Chatwoot asks for a server 4 times that size, about $${THEIR_SERVER} on the same host.`,
  },
  {
    question: "Aren't both of these open source?",
    answer:
      "They are. The difference is that Chatwoot's free edition leaves out SSO, SLAs, audit logs, roles, and Captain AI on your own server. dimmi's MIT build has all of them.",
  },
  {
    question: "Do seats cost anything on dimmi Cloud?",
    answer: `No. The plan is $${MONTHLY_FEE} a month for the whole team, with ${INCLUDED_CONVERSATIONS} conversations included. Add engineers, founders, and part-time helpers without changing the bill.`,
  },
  {
    question: "Can you help me move from Chatwoot?",
    answer:
      "Ask in the chat on this page. Our agent will ask what you run today and plan the move with you, whether you land on dimmi Cloud or your own server.",
  },
];

export function VsChatwootPage() {
  return (
    <VsPage
      rival="Chatwoot"
      title="Unlimited seats, and AI agents that follow your procedures and get things done."
      lede="dimmi gives every teammate a free seat and lets you build as many AI agents as you need. Connect your API or MCP server, and they can process refunds and orders, with your approval."
      checks={["Unlimited seats", "AI that takes action", "Free to self-host"]}
      table={{
        title: "Where dimmi goes further than Chatwoot.",
        body: "Both are open source and both cover the shared inbox. These are the places dimmi does more.",
        rows: ROWS,
        source:
          "Chatwoot prices from chatwoot.com/pricing and its self-hosted plans, and its server minimum from its developer docs, checked November 27, 2026.",
      }}
      cost={{
        title: "Add every teammate you want, and the bill stays put.",
        body: "Chatwoot Cloud charges per seat. We charge $19 a month and then per conversation, so hiring doesn't change the price. We compare Chatwoot's Business plan, which has the teams and automation rules dimmi includes.",
        chart: <CostBars rival="Chatwoot" label="Seats" options={TEAMS} start={1} />,
      }}
      extras={{
        title: "Where dimmi's AI goes further.",
        body: "Chatwoot handles the inbox well. dimmi's AI does more of the work, and every part of it is in the free build.",
        items: [
          {
            title: "An AI agent for every queue",
            body: "Give billing, onboarding, and each brand an AI agent of its own, with its own docs, tone, and handoff rules.",
            shot: "agent-studio-compare",
            alt: "dimmi agent studio comparing a draft agent's answers against the live agent",
          },
          {
            title: "Procedures, tested first",
            body: "Run a refund procedure against dozens of test chats and see where it slips before a customer ever does.",
            shot: "procedure-simulations",
            alt: "Simulation results for a dimmi procedure, with passing and failing test chats",
          },
          {
            title: "Refunds done in the chat",
            body: "Connect your API or MCP server. The agent looks up an order right away, and a refund waits for the customer or a teammate to say yes.",
            shot: "procedure",
            alt: "A dimmi procedure for refunding a duplicate charge, with a step that calls the billing system",
          },
        ],
      }}
      selfHost={{
        title: "Already running Chatwoot yourself?",
        body: "dimmi fits on a smaller server, and SSO, roles, and AI come switched on without a licence key.",
      }}
      move={{
        title: "Free help moving from Chatwoot, to our cloud or your server.",
        body: "Tell us how you run Chatwoot today and we'll plan the switch with you at no cost, from channels to help center.",
        ask: "I need help moving from Chatwoot.",
        steps: [
          {
            title: "Ask in the chat",
            body: "Our agent asks how you run Chatwoot now and where you want dimmi to live.",
          },
          {
            title: "Plan the switch",
            body: "We work out your channels, teammates, and help center articles with you.",
          },
          {
            title: "Switch when you're ready",
            body: "Keep Chatwoot running while your team settles in, then point your channels at dimmi.",
          },
        ],
      }}
      questions={QUESTIONS}
      related={[
        { href: "/vs/intercom", rival: "Intercom" },
        { href: "/vs/crisp", rival: "Crisp" },
        { href: "/vs/tawk-to", rival: "tawk.to" },
      ]}
      closing="Bring your whole team and every AI agent, without paying per seat."
    />
  );
}
