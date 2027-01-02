/*
 * dimmi vs Zendesk (`/vs/zendesk`). Zendesk prices by the seat, charges
 * again for every AI resolution, and sells its agent assistant as an
 * add-on, so the page leads with free seats, AI at cents a conversation,
 * and Operator included.
 */

import { CompareBars } from "../../pricing/comparison";
import { FREE_CONVERSATIONS, INCLUDED_CONVERSATIONS, MONTHLY_FEE } from "../../pricing/prices";
import { VsPage, type VsRow } from "../../vs/vs-page";

const ROWS: VsRow[] = [
  {
    label: "Seats",
    dimmi: { value: "Unlimited, free", note: "No seat to buy, ever" },
    rival: { value: "$55 to $115 a seat", note: "Suite plans, billed yearly" },
  },
  {
    label: "AI agent",
    dimmi: { value: "$0.05 to $0.15 a conversation", note: "Charged once, however long the chat runs" },
    rival: { value: "$1.50 to $2 a resolution", note: "On top of the seat price" },
  },
  {
    label: "AI for teammates",
    dimmi: { value: "Operator, included", note: "Summaries, drafts, and changes you approve" },
    rival: { value: "Copilot, $50 a seat", note: "An add-on, billed yearly" },
  },
  {
    label: "Actions",
    dimmi: { value: "Your API or MCP server", note: "With the customer's or your team's approval" },
    rival: { value: "Action Builder", note: "Use past your allowance is billed" },
  },
  {
    label: "SLAs and routing",
    dimmi: { value: "Every workspace", note: "SLAs, round robin, and business hours" },
    rival: { value: "Suite Professional", note: "Skills-based routing at $115 a seat" },
  },
  {
    label: "Custom roles",
    dimmi: { value: "Every workspace", note: "Give any teammate narrower access" },
    rival: { value: "Suite Enterprise", note: "Priced through sales" },
  },
  {
    label: "Free to start",
    dimmi: { value: `First ${FREE_CONVERSATIONS} conversations`, note: "Take 30 days to try it all" },
    rival: { value: "Free trial", note: "Then a paid plan" },
  },
  {
    label: "Hosting",
    dimmi: { value: "Our cloud or your server", note: "Free and open source" },
    rival: { value: "Zendesk's cloud", note: "Closed source" },
  },
];

const QUESTIONS = [
  {
    question: "What does Zendesk's AI agent cost?",
    answer:
      "Zendesk bills each automated resolution: $1.50 when you commit to a volume, $2 when you pay as you go. That's on top of $55 to $115 a seat. On dimmi you pay $0.05 to $0.15 per AI conversation, or your provider's token cost when you plug in a key.",
  },
  {
    question: "Is Operator the same as Copilot?",
    answer:
      "They do similar jobs: summing up tickets and drafting replies. Operator can also answer questions about your workspace and propose changes you approve. Zendesk adds $50 per agent for Copilot; Operator ships with dimmi at no charge.",
  },
  {
    question: "Do customers have to talk to the AI?",
    answer:
      "No. You choose which channels and topics the agent handles. When a chat needs a person, it hands over to a teammate with a summary, so nobody has to repeat themselves.",
  },
  {
    question: "What does dimmi charge for, then?",
    answer: `One fee of $${MONTHLY_FEE} covers ${INCLUDED_CONVERSATIONS} conversations each month. Beyond those, every extra one has a price that falls as your volume climbs, and a cap keeps the total in check. Seats, workflows, and SLAs cost nothing extra.`,
  },
  {
    question: "Do we need Suite Professional for SLAs?",
    answer:
      "On Zendesk, SLA policies and skills-based routing come with Suite Professional, at $115 a seat billed yearly. On dimmi, SLA timers, business hours, and round robin are part of every workspace.",
  },
  {
    question: "Does dimmi have a help center?",
    answer:
      "Yes, on your own domain. Customers and the AI agent read the same articles, each article has a Markdown copy for AI tools, and you get a nudge when a translation falls behind.",
  },
  {
    question: "Can we run dimmi on our own servers?",
    answer:
      "Yes. dimmi is MIT licensed. Your team can run the whole product on infrastructure you control, with every feature on and no licence fee.",
  },
  {
    question: "Will you help us leave Zendesk?",
    answer:
      "Gladly, and for free. Message us from this page, describe your Zendesk setup, and our team will map out the move.",
  },
];

export function VsZendeskPage() {
  return (
    <VsPage
      rival="Zendesk"
      title="A Zendesk alternative where seats are free and AI costs cents."
      lede="Zendesk charges $55 to $115 a seat, then $1.50 to $2 for each AI resolution. On dimmi seats cost nothing, and an AI conversation runs $0.05 to $0.15."
      checks={["Unlimited seats", "AI from 5 cents a chat", "Operator for every teammate"]}
      table={{
        title: "Zendesk and dimmi, feature for feature.",
        body: "Zendesk spreads its features across Support and Suite plans and sells AI help for agents separately. dimmi puts all of it in one plan.",
        rows: ROWS,
        source:
          "Zendesk prices from zendesk.com/pricing, checked November 30, 2026, a month and billed yearly unless noted.",
      }}
      cost={{
        title: "Run your own numbers against Suite Team.",
        body: "Choose how many conversations you handle in a month. We price Zendesk at $69 a seat paid monthly, with $2 for every AI resolution beyond 5 a seat.",
        chart: <CompareBars only="Zendesk" />,
      }}
      extras={{
        title: "Included here, sold separately there.",
        body: "Some of what Zendesk charges extra for comes with every dimmi workspace, and a few things it doesn't have at all.",
        items: [
          {
            title: "Operator, no seat fee",
            body: "Every teammate gets summaries, drafted replies, and setting changes they approve, without a $50 add-on.",
            shot: "inbox-operator",
            alt: "Operator panel in the dimmi inbox summing up a long customer thread",
          },
          {
            title: "Procedures for whole requests",
            body: "Write how your team handles a refund or a cancellation, test it on sample chats, then switch it on.",
            shot: "procedure-simulations",
            alt: "Simulation results for a dimmi procedure, with passing and failing test chats",
          },
          {
            title: "Reports you can click into",
            body: "Every number opens the conversations behind it, so you can see which chats actually missed the SLA.",
            shot: "vs-reports",
            alt: "dimmi reports overview with first response time, resolution time, and conversation volume",
          },
        ],
      }}
      selfHost={{
        title: "Tired of renting your help desk?",
        body: "dimmi is MIT licensed. Run it on your own servers, keep the data there, and nothing gets billed per seat.",
      }}
      move={{
        title: "Leave Zendesk with free help from our team.",
        body: "Describe your Zendesk setup, from ticket fields to help center articles, and our team maps out the switch.",
        ask: "I need help moving from Zendesk.",
        steps: [
          {
            title: "Tell us your setup",
            body: "Our agent asks about your plans, channels, and the triggers you rely on.",
          },
          { title: "Plan it together", body: "Your groups, views, and articles each get a matching home in dimmi." },
          {
            title: "Cut over in your time",
            body: "Keep both open for a while, and switch channels over once agents feel at home.",
          },
        ],
      }}
      questions={QUESTIONS}
      related={[
        { href: "/vs/intercom", rival: "Intercom" },
        { href: "/vs/help-scout", rival: "Help Scout" },
        { href: "/vs/chatwoot", rival: "Chatwoot" },
      ]}
      closing="Seats for the whole team, and AI that costs cents."
    />
  );
}
