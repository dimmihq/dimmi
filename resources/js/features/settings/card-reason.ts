/*
 * Why a workspace's dashboard waits for a card, in one sentence.
 */
import { type BillingLine, type BillingUsage, formatMoney } from "@/lib/api/billing";

/*
 * What each kind of bill line is called in the sentence. A free allowance
 * shares its name with the usage it comes off, so the two cancel out.
 */
const names: Record<BillingLine["kind"], string> = {
  plan: "the monthly plan",
  conversations_ai: "conversations past the free ones",
  conversations_human: "conversations past the free ones",
  free_conversations: "conversations past the free ones",
  included_conversations: "conversations past the free ones",
  credits: "AI credits past the free ones",
  free_credits: "AI credits past the free ones",
  videos: "tutorial videos past the free ones",
  included_videos: "tutorial videos past the free ones",
  email: "broadcast and series emails",
  voice_calls: "voice calls",
  carried: "earlier months",
};

/*
 * cardReason says what the workspace owes money for. Once its free start
 * ended, the monthly plan is what it needs a card for. A bill of nothing
 * names no cause: the card was asked for before a broadcast was sent, or
 * in an earlier month. The same goes for a teammate who may not read the
 * bill.
 */
export function cardReason(name: string, usage?: BillingUsage): string {
  if (usage?.free_ended) {
    const plan = `${formatMoney(usage.plan_amount_minor, usage.currency)} a month`;
    const included = `${usage.included_conversations.toLocaleString("en")} conversations included`;

    return `${name}'s free start is over. The plan is ${plan}, with ${included}.`;
  }

  const owed = new Map<string, number>();
  for (const line of usage?.lines ?? []) {
    owed.set(names[line.kind], (owed.get(names[line.kind]) ?? 0) + line.amount_minor);
  }

  const causes = [...owed].filter(([, amount]) => amount > 0).map(([cause]) => cause);
  if (!usage || usage.total_minor <= 0 || causes.length === 0) {
    return `${name} used a paid feature, or tried to send a broadcast, without a card on file.`;
  }

  const listed = new Intl.ListFormat("en", { type: "conjunction" }).format(causes);

  return `${name} owes ${formatMoney(usage.total_minor, usage.currency)} so far this month for ${listed}.`;
}
