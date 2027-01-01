import { BookOpen, Bug, ChatCircleDots, EnvelopeSimple, Lightbulb, ShieldCheck } from "@phosphor-icons/react";

import { Features, MonoLink, Points, Section, SplitHead, Tag } from "../components/container";
import { Questions } from "../components/product-page";
import { LEGAL_CONTACTS } from "../legal/constants";
import { GITHUB_URL, HELP_URL } from "../links";

const MAIL_URL = `mailto:${LEGAL_CONTACTS.support}`;

const ways = [
  {
    icon: ChatCircleDots,
    title: "Chat with us",
    body: "Open the chat button in the corner of this page. Our AI agent reads the docs and hands you to a person when it gets stuck.",
  },
  {
    icon: EnvelopeSimple,
    title: "Send an email",
    body: "Billing, account access, or anything with customer data in it belongs here. A teammate reads it.",
    link: { href: MAIL_URL, label: LEGAL_CONTACTS.support },
  },
  {
    icon: BookOpen,
    title: "Look it up",
    body: "Set-up guides, the API reference, and self-hosting steps. Search takes a whole question.",
    link: { href: "/docs", label: "Read the docs" },
  },
  {
    icon: Bug,
    title: "Report a bug",
    body: "Our issue tracker is public, so check whether somebody beat you to it. Leave customer data out.",
    link: { href: `${GITHUB_URL}/issues/new/choose`, label: "Open an issue" },
  },
  {
    icon: Lightbulb,
    title: "Ask for a feature",
    body: "Post it on our feedback board or vote for one that is there. We write to voters when it ships.",
    link: { href: `${HELP_URL}/feedback`, label: "See the board" },
  },
  {
    icon: ShieldCheck,
    title: "Report a security hole",
    body: "Please keep it out of public issues. GitHub's private report reaches us, and so does email.",
    link: { href: `${GITHUB_URL}/security/advisories/new`, label: "Report in private" },
  },
];

const details = [
  { title: "What you tried", body: "The page you were on, or the request you sent." },
  { title: "What you saw", body: "The exact error text beats a description of it. A screenshot beats both." },
  { title: "Where dimmi runs", body: "Our cloud, or your own server and its version number." },
];

const guides = [
  { href: "/docs/quickstart", label: "Set up a workspace" },
  { href: "/docs/developers/mcp", label: "Connect Claude or ChatGPT" },
  { href: "/docs/self-hosting", label: "Run it on your server" },
  { href: "/privacy", label: "Privacy policy" },
];

const questions = [
  {
    question: "The dimmi plugin in Claude or ChatGPT stopped working. What now?",
    answer:
      "Disconnect dimmi in Claude or ChatGPT, connect it again, and pick the workspace you want. If a tool still fails, email us its name and the error text. You can end the connection from our side too, in Settings, then Connected apps.",
  },
  {
    question: "Do you help people who self-host?",
    answer:
      "Bring us bugs and set-up questions through any channel on this page. We can't sign in to your server, so include the version number and the log lines around the error.",
  },
  {
    question: "I use a product that runs on dimmi. Can you help me?",
    answer:
      "The company you were talking to holds your conversation, and we can't answer for them. Reply in the same chat or email thread and their team will see it.",
  },
  {
    question: "How do I delete my account or my data?",
    answer: `Email ${LEGAL_CONTACTS.support} from the address on the account. The privacy policy lists what we keep, and for how long.`,
  },
];

export function SupportPage() {
  return (
    <>
      <section className="bg-background-full">
        <div className="mx-auto flex w-full max-w-[1200px] flex-col items-center gap-6 border-x border-separator-border px-5 pt-20 pb-16 text-center sm:px-12 md:pt-28">
          <Tag className="self-center">Support</Tag>
          <h1 className="max-w-3xl text-[60px] leading-[1.04] font-medium tracking-[-0.035em] text-balance text-text-primary max-md:text-[46px] max-sm:text-[36px]">
            Stuck? Ask the people who build dimmi.
          </h1>
          <p className="max-w-xl text-[18px] leading-7 text-pretty text-text-secondary">
            We run our own support on dimmi, so your question lands in the same inbox we sell. Free workspaces included.
          </p>
        </div>
      </section>
      <Section>
        <Features items={ways} />
      </Section>
      <Section frameClassName="flex flex-col gap-12">
        <SplitHead
          tag="Before you write"
          title="Three details save us both a round of questions."
          body="Leave passwords, API keys, and card numbers out of your message. We never need them."
        />
        <Points items={details} className="grid gap-x-6 md:grid-cols-3" />
        <div className="flex flex-wrap gap-x-10 gap-y-4 border-t border-separator-border pt-8">
          {guides.map((guide) => (
            <MonoLink key={guide.href} href={guide.href}>
              {guide.label}
            </MonoLink>
          ))}
        </div>
      </Section>
      <Questions body="Plugin trouble, self-hosting, and your data." items={questions} />
    </>
  );
}
