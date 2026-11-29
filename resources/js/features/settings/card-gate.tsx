/*
 * What a workspace without a card sees as it uses up the month's free
 * conversations. Past half of them, the sidebar shows owners and admins
 * how many are left and where to add a card. Once the workspace owes
 * money, the dashboard closes and this screen says why: how many free
 * conversations it had, what a card is for, what it costs to add one,
 * and that nothing customers see has stopped. Only owners and admins
 * can add a card, so everyone else is told to ask one of them.
 */
import { RiArrowRightSLine } from "@remixicon/react";
import { useQuery } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";

import { Button } from "@/components/base/buttons/button";
import { ProgressBar, ProgressTrack } from "@/components/base/progress/progress";
import { type BillingUsage, billingQuery, billingUsageQuery, conversationsUsed } from "@/lib/api/billing";
import { callerQuery } from "@/lib/api/workspace";
import { cx } from "@/utils/cx";

import { useAccount } from "./use-account";

/*
 * useCanAddCard reports whether the person on screen may add a card.
 */
function useCanAddCard(workspace: string): boolean {
  const { data: caller } = useQuery(callerQuery(workspace));

  return (caller?.member?.permissions ?? []).includes("billing:write");
}

/*
 * FreeUsed draws how many of the month's free conversations are gone.
 */
function FreeUsed({ usage }: { usage: BillingUsage }) {
  const used = conversationsUsed(usage);
  const free = usage.free_conversations;

  return (
    <ProgressBar
      aria-label="Free conversations used this month"
      label="Free conversations this month"
      value={Math.min(used, free)}
      maxValue={free}
      valueLabel={`${Math.min(used, free)} of ${free} used`}
      description={used > free ? `${used - free} more since then, waiting to be billed` : undefined}
    />
  );
}

/*
 * Reason is one line of why the workspace needs a card.
 */
function Reason({ title, children }: { title: string; children: string }) {
  return (
    <li className="flex flex-col gap-0.5">
      <span className="text-body-medium text-text-primary">{title}</span>
      <span className="text-body-2-regular text-text-secondary">{children}</span>
    </li>
  );
}

/*
 * CardGatePanel is the screen over the dashboard while the workspace
 * waits for a card.
 */
export function CardGatePanel() {
  const account = useAccount();
  const workspace = account.workspace.id;
  const canAdd = useCanAddCard(workspace);
  const { data: usage } = useQuery({ ...billingUsageQuery(workspace), enabled: canAdd });
  const navigate = useNavigate();
  const free = usage?.free_conversations ?? 100;
  const past = usage ? conversationsUsed(usage) > free : true;

  return (
    <div role="alert" className="flex h-full min-w-0 flex-1 items-center justify-center overflow-y-auto p-6">
      <div className="flex w-full max-w-lg flex-col gap-5 rounded-3xl border border-border-button-default bg-background-secondary-default p-6">
        <div className="flex flex-col gap-1.5">
          <h1 className="text-title-3-semibold text-text-primary">
            {canAdd ? "Add a card to keep using dimmi" : "This workspace needs a card"}
          </h1>
          <p className="text-body-regular text-text-secondary">
            {past
              ? `${account.workspace.name} used all ${free} of this month's free conversations. Everything after them is billed, so dimmi needs a card on file before the dashboard opens again.`
              : `Broadcasts are billed by the email, so dimmi needs a card on file before ${account.workspace.name} sends one. The dashboard opens again as soon as a card is added.`}
          </p>
        </div>

        {usage ? <FreeUsed usage={usage} /> : null}

        <ul className="flex flex-col gap-3">
          <Reason title="Your customers notice nothing">
            The messenger, AI agent, workflows, channels and webhooks keep running, and every new conversation is kept.
            Only the dashboard waits.
          </Reason>
          {canAdd ? (
            <Reason title="Adding a card takes a minute">
              We make a small check on the card and refund it straight away. Nothing else is charged now.
            </Reason>
          ) : (
            <Reason title="An owner or admin adds the card">
              Only owners and admins can manage billing. We emailed them; ask one of them to add a card in Settings,
              Billing.
            </Reason>
          )}
          <Reason title="You pay for what you use, once a month">
            On the 1st we invoice last month's usage and charge the card. The first conversations every month stay free.
          </Reason>
        </ul>

        {canAdd ? (
          <div className="flex flex-wrap items-center gap-2">
            <Button onClick={() => void navigate({ to: "/d/settings/$section", params: { section: "billing" } })}>
              Add a card
            </Button>
            <Button
              variant="secondary"
              onClick={() => void navigate({ to: "/d/settings/$section", params: { section: "usage" } })}
            >
              See this month's usage
            </Button>
          </div>
        ) : null}
      </div>
    </div>
  );
}

/*
 * FreeConversationsMeter sits at the foot of the sidebar for owners and
 * admins of a workspace without a card, once half the month's free
 * conversations are gone: how many are left, and where to add a card.
 */
export function FreeConversationsMeter({ workspace }: { workspace: string }) {
  const { cloud } = useAccount();
  const canAdd = useCanAddCard(workspace);
  const { data: account } = useQuery({ ...billingQuery(workspace), enabled: cloud && canAdd });
  const cardless = account?.status === "free" && account.cards.length === 0;
  const { data: usage } = useQuery({ ...billingUsageQuery(workspace), enabled: cardless });

  if (!usage || !cardless || usage.free_conversations <= 0) {
    return null;
  }

  const used = Math.min(conversationsUsed(usage), usage.free_conversations);
  const share = (used / usage.free_conversations) * 100;
  if (share < 50) {
    return null;
  }

  return (
    <Link
      to="/d/settings/$section"
      params={{ section: "billing" }}
      className={cx(
        "flex flex-col gap-2 rounded-xl border border-border-button-default px-3 py-2.5 no-underline outline-none",
        "transition-colors duration-150 hover:bg-background-secondary-hover focus-visible:ring-2 focus-visible:ring-border-focus-ring",
      )}
    >
      <span className="flex items-center justify-between gap-2">
        <span className="text-body-2-medium text-text-primary tabular-nums">
          {used} of {usage.free_conversations} free conversations
        </span>
        <RiArrowRightSLine aria-hidden className="size-4 shrink-0 text-foreground-icon-tertiary" />
      </span>
      <ProgressTrack percentage={share} size="sm" />
      <span className="text-caption-1-medium text-text-secondary">
        {share >= 100
          ? "All used. Add a card now so the dashboard stays open."
          : "Add a card before they run out to keep the dashboard open."}
      </span>
    </Link>
  );
}
