/*
 * dimmi vs tawk.to (`/vs/tawk-to`). Both let the whole team in for free,
 * so there's no seat chart here: the page is about what the AI can do and
 * who owns the software.
 */
import { FREE_CONVERSATIONS } from "../../pricing/prices";
import { VsPage, type VsRow } from "../../vs/vs-page";

const ROWS: VsRow[] = [
  {
    label: "Seats",
    dimmi: { value: "Unlimited, free", note: "Every teammate" },
    rival: { value: "Unlimited, free", note: "Every agent" },
  },
  {
    label: "AI agent",
    dimmi: { value: "$0.05 to $0.15 a conversation", note: "You pay for what it answers" },
    rival: { value: "AI Assist, from $29 a month", note: "Higher tiers at $99 and $399" },
  },
  {
    label: "What the AI can do",
    dimmi: { value: "Act in your own systems", note: "Refunds and orders through your API or MCP" },
    rival: { value: "AI workflows", note: "Routing, qualifying, and follow-ups" },
  },
  {
    label: "How the AI learns",
    dimmi: { value: "Articles and procedures", note: "Playbooks you test before they go live" },
    rival: { value: "Your knowledge base", note: "Answers from your help articles" },
  },
  {
    label: "AI for your team",
    dimmi: { value: "Operator, included", note: "Briefs threads and runs approved actions" },
    rival: { value: "AI Assist", note: "Built to answer customers" },
  },
  {
    label: "Removing the badge",
    dimmi: { value: "$39, one time", note: "₦39,000 in naira, and free on your own server" },
    rival: { value: "$29 a month", note: "Recurring, for each website" },
  },
  {
    label: "Source code",
    dimmi: { value: "MIT licensed", note: "Run it on a server you control" },
    rival: { value: "Closed source", note: "tawk.to's cloud only" },
  },
];

const QUESTIONS = [
  {
    question: "tawk.to is free. Why would I pay for dimmi?",
    answer: `You might not. Your first ${FREE_CONVERSATIONS} conversations on dimmi Cloud are free, and the open-source build costs nothing to run on your own server. After that, you pay us for each conversation your AI and your team handle on our cloud.`,
  },
  {
    question: "What can dimmi's AI do that a chatbot can't?",
    answer:
      "It follows the procedures you write, step by step, and calls your systems along the way. It can look up an order, issue a refund, or change a plan, and it asks a teammate before anything it can't undo.",
  },
  {
    question: "How do I know a procedure works before customers see it?",
    answer:
      "Run it against a set of test chats first. You'll see each run's steps and where it went wrong, then fix the wording and run them again.",
  },
  {
    question: "Is tawk.to's AI Assist cheaper?",
    answer:
      "At low volume it can be. AI Assist starts at $29 a month, with a free tier for small volume. dimmi charges per conversation, so a quiet month costs little and a busy one costs more, and you can set a cap on the total.",
  },
  {
    question: "What does Operator do?",
    answer:
      "Operator is an AI assistant for your team, not your customers. It sums up long threads, drafts replies, answers questions about your workspace, and proposes changes you approve with a click.",
  },
  {
    question: "Can I host it myself?",
    answer:
      "Yes. The whole product is MIT licensed. Put it on your own server and every feature is turned on, with no badge and nothing to pay us.",
  },
  {
    question: "Does dimmi do more than live chat?",
    answer:
      "It brings chat, email, WhatsApp, Instagram, Facebook Messenger, and Slack into one inbox, with tickets, workflows, a help center, and a changelog alongside.",
  },
  {
    question: "Will you help me move from tawk.to?",
    answer:
      "Yes, and it's free. Start a chat right here, say you're coming from tawk.to, and we'll map out the move with you.",
  },
];

export function VsTawkToPage() {
  return (
    <VsPage
      rival="tawk.to"
      title="AI that does the work, on a support desk you can own."
      lede="tawk.to gives you free live chat and sells AI as an add-on. dimmi's AI agents follow your procedures, act in your own systems, and run on code you can host yourself."
      checks={["AI that takes action", "Open source", "Every channel in one inbox"]}
      table={{
        title: "dimmi next to tawk.to.",
        body: "Both let your whole team in for free. The differences are in what the AI can do and who owns the software.",
        rows: ROWS,
        source: "tawk.to prices from tawk.to/add-ons, checked November 30, 2026.",
      }}
      extras={{
        title: "Where dimmi's AI goes past answering.",
        body: "tawk.to's AI Assist answers from your knowledge base. dimmi's AI also takes steps for the customer and helps your team.",
        items: [
          {
            title: "Test runs before launch",
            body: "Try a new procedure on dozens of made-up chats and read every step it took before a real customer sees it.",
            shot: "procedure-simulations",
            alt: "Simulation results for a dimmi procedure, with passing and failing test chats",
          },
          {
            title: "Operator for the team",
            body: "Your teammates get their own AI. It catches them up on a long thread and drafts the next reply.",
            shot: "inbox-operator",
            alt: "Operator panel in the dimmi inbox summing up a long customer thread",
          },
          {
            title: "Draft versus Live",
            body: "Edit an AI agent's guidance and compare its new answers with the live ones before you switch over.",
            shot: "agent-studio-compare",
            alt: "dimmi agent studio comparing a draft agent's answers against the live agent",
          },
        ],
      }}
      selfHost={{
        title: "Prefer to own the software too?",
        body: "Every line of dimmi is on GitHub under MIT. Run it yourself and keep each chat in your own database.",
      }}
      move={{
        title: "Leave tawk.to with a hand from our team, at no cost.",
        body: "Tell us how you use tawk.to and we'll plan the switch with you, from the chat on your site to your help articles.",
        ask: "I need help moving from tawk.to.",
        steps: [
          {
            title: "Say hello in the chat",
            body: "Our agent asks which sites you run tawk.to on and what you need from day one.",
          },
          { title: "Set up together", body: "We work out your teammates, articles, and channels with you." },
          { title: "Change the snippet", body: "Replace tawk.to's script with dimmi's when your team is ready." },
        ],
      }}
      questions={QUESTIONS}
      related={[
        { href: "/vs/intercom", rival: "Intercom" },
        { href: "/vs/chatwoot", rival: "Chatwoot" },
        { href: "/vs/crisp", rival: "Crisp" },
      ]}
      closing="Keep chat free, and let the AI handle the work."
    />
  );
}
