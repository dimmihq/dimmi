/*
 * dimmi vs Intercom (`/vs/intercom`), on the shared /vs layout: the
 * pricing page's bars narrowed to Intercom, and the free move across with
 * the dimmi CLI.
 */
import { CompareBars } from "../../pricing/comparison";
import { FREE_CONVERSATIONS } from "../../pricing/prices";
import { type VsExtra, VsPage, type VsRow } from "../../vs/vs-page";

const ROWS: VsRow[] = [
  {
    label: "Best for",
    dimmi: { value: "Software teams", note: "Every channel, AI, and the whole team in one inbox" },
    rival: { value: "Teams deep in Intercom", note: "Built around its app store and add-ons" },
  },
  {
    label: "Seats",
    dimmi: { value: "Free, unlimited", note: "Engineers and founders join at no cost" },
    rival: { value: "$19, $85, or $132 a seat", note: "Billed yearly, $19 is for new customers" },
  },
  {
    label: "Free to start",
    dimmi: { value: `First ${FREE_CONVERSATIONS} conversations`, note: "30 days, every feature, no card" },
    rival: { value: "14-day trial", note: "Then a paid plan" },
  },
  {
    label: "AI agent",
    dimmi: { value: "$0.05 to $0.15 a conversation", note: "Cheaper as you grow, less with your own key" },
    rival: { value: "$0.99 per Fin resolution", note: "On top of seats" },
  },
  {
    label: "WhatsApp",
    dimmi: { value: "Included, no markup", note: "Meta bills you for messages directly" },
    rival: { value: "Paid channel", note: "Messages billed through Intercom" },
  },
  {
    label: "Your own AI key",
    dimmi: { value: "OpenAI, Anthropic, and more", note: "Your provider bills you for tokens" },
    rival: { value: "Not offered", note: "Fin runs on Intercom's models" },
  },
  {
    label: "Workflows and SLAs",
    dimmi: { value: "Every workspace", note: "Round robin and business hours too" },
    rival: { value: "From $85 a seat", note: "SLAs need Expert at $132" },
  },
  {
    label: "More than one brand",
    dimmi: { value: "Every workspace", note: "Unlimited help centers and agents" },
    rival: { value: "Expert, $132 a seat", note: "Billed yearly" },
  },
  {
    label: "AI for teammates",
    dimmi: { value: "Operator, included", note: "Briefs threads and drafts replies" },
    rival: { value: "Copilot, $29 a seat", note: "Add-on, per teammate" },
  },
  {
    label: "Feedback and changelog",
    dimmi: { value: "Built in", note: "Customers vote, then hear when it ships" },
    rival: { value: "Not offered", note: "Bolt on another product" },
  },
  {
    label: "Hosting",
    dimmi: { value: "Our cloud or your server", note: "MIT licensed, same code either way" },
    rival: { value: "Intercom's cloud", note: "Closed source" },
  },
];

const EXTRAS: VsExtra[] = [
  {
    title: "Your own model key",
    body: "Connect OpenAI or Anthropic, and AI conversations bill at the human rate. That's 50% to 80% off the AI price.",
    shot: "vs-byo-key",
    alt: "dimmi AI providers settings with managed models connected and a button to add your own provider key",
  },
  {
    title: "Operator for every teammate",
    body: "Ask Operator to sum up a 40-message thread or draft the reply. Every teammate gets it, with no seat add-on.",
    shot: "inbox-operator",
    alt: "Operator panel in the dimmi inbox summing up a long customer thread",
  },
  {
    title: "Procedures the agent follows",
    body: "Write your refund policy in plain English. The agent follows it, and a person signs off on anything permanent.",
    shot: "procedure",
    alt: "A dimmi procedure for refunding a duplicate charge, written as plain steps",
  },
];

const QUESTIONS = [
  {
    question: "Can dimmi replace Intercom for my team?",
    answer:
      "For a software company running chat, email, Slack, WhatsApp, tickets, a help center, and an AI agent, it can. You can bring your history over and keep Intercom running until you're happy.",
  },
  {
    question: "Why does Fin cost more as it gets better?",
    answer:
      "Intercom charges $0.99 each time Fin resolves a chat, on top of your seats. A better agent resolves more chats, so the bill grows with it. We price the conversation, whoever answers it.",
  },
  {
    question: "What does my own AI key change?",
    answer:
      "Add an OpenAI, Anthropic, or compatible key, and your provider bills you for tokens directly. On dimmi Cloud, those AI conversations then cost the same as the ones your team answers.",
  },
  {
    question: "Is the migration really free?",
    answer:
      "Yes, on dimmi Cloud and on your own server. The CLI is open source, and if you'd like a hand, message us from this page and our team will help you move.",
  },
  {
    question: "Will I lose my Intercom history?",
    answer:
      "You keep it. The CLI copies conversations, customers, tickets, help articles, and macros. Nothing it brings over emails a customer, starts a workflow, or wakes the AI agent.",
  },
  {
    question: "Can I run both while my team tries dimmi?",
    answer:
      "Yes. Import once, keep Intercom live, and run the import again on the day you switch. It picks up where it stopped and never brings the same record twice.",
  },
  {
    question: "How long does a big workspace take to move?",
    answer:
      "A few years of history can take a few hours. You can stop the import whenever you like and start it again later, and it carries on from where it left off.",
  },
];

export function VsIntercomPage() {
  return (
    <VsPage
      rival="Intercom"
      title="Open-source support with free seats and no $0.99 resolution fees."
      lede="dimmi puts every channel in one inbox, with an AI agent at $0.05 to $0.15 a conversation instead of $0.99 a resolution. Bring your Intercom history over for free."
      checks={["Unlimited seats", `First ${FREE_CONVERSATIONS} conversations free`, "Free migration"]}
      table={{
        title: "How dimmi and Intercom compare.",
        body: "Intercom keeps workflows, SLAs, and extra brands for its pricier seats. We put them in every workspace for $19 a month.",
        rows: ROWS,
        source: "Intercom prices from intercom.com/pricing, checked January 2, 2027, a month and billed yearly.",
      }}
      cost={{
        title: "Stop paying $0.99 every time Fin closes a chat.",
        body: "Pick your monthly volume. Intercom's number is Essential at $19 a seat, its yearly price for new customers, plus Fin on 6 in 10 of the chats it answers.",
        chart: <CompareBars only="Intercom" />,
      }}
      extras={{
        title: "More than Intercom, for less.",
        body: "A few things you'd pay extra for at Intercom, or can't get there at all, come with every dimmi workspace.",
        items: EXTRAS,
      }}
      selfHost={{
        title: "Rather keep it on your own server?",
        body: "The self-hosted build runs the same MIT code, with every feature, on a server you pay for.",
      }}
      move={{
        title: "Free migration from Intercom, on our cloud or your server.",
        body: "Whether you run dimmi Cloud or your own server, we'll help you bring everything over at no cost. Your customers won't notice a thing.",
        ask: "I need help moving from Intercom.",
        guide: "/docs/migrate/intercom",
        steps: [
          {
            title: "Ask in the chat",
            body: "Tell our agent you're moving from Intercom, and it sets up the move with you.",
          },
          {
            title: "Your history comes across",
            body: "Conversations, customers, tickets, help articles, and macros. Nothing emails your customers.",
          },
          {
            title: "Switch when you're ready",
            body: "Run both side by side for a week or two, then swap the chat on your site.",
          },
        ],
      }}
      questions={QUESTIONS}
      related={[
        { href: "/vs/chatwoot", rival: "Chatwoot" },
        { href: "/vs/zendesk", rival: "Zendesk" },
        { href: "/vs/help-scout", rival: "Help Scout" },
      ]}
      closing="Keep your Intercom history and drop the per-seat bill."
    />
  );
}
