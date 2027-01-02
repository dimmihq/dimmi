/*
 * What a workspace without a card sees as it uses up its free
 * conversations and free days. Past half of them, the sidebar shows owners
 * and admins how many are left and where to add a card. Once the free start
 * ends or the workspace owes money, the dashboard closes and this screen says why, briefly, and
 * what customers notice: the AI agent stops once the free start
 * ends, and their messages keep arriving. Only owners and admins
 * can add a card, so everyone else is told to ask one of them.
 */
import { RiArrowRightSLine } from "@remixicon/react";
import { useQuery } from "@tanstack/react-query";
import { Link, useNavigate } from "@tanstack/react-router";

import { Button } from "@/components/base/buttons/button";
import { Notification } from "@/components/base/notification/notification";
import { ProgressBar, ProgressTrack } from "@/components/base/progress/progress";
import { type BillingUsage, billingQuery, billingUsageQuery } from "@/lib/api/billing";
import { callerQuery } from "@/lib/api/workspace";
import { cx } from "@/utils/cx";

import { cardReason } from "./card-reason";
import { useAccount } from "./use-account";

/*
 * useCanAddCard reports whether the person on screen may add a card.
 */
function useCanAddCard(workspace: string): boolean {
  const { data: caller } = useQuery(callerQuery(workspace));

  return (caller?.member?.permissions ?? []).includes("billing:write");
}

/*
 * day writes a day for a reader, such as 31 January.
 */
function day(at: string): string {
  return new Intl.DateTimeFormat(undefined, { day: "numeric", month: "long" }).format(new Date(at));
}

/*
 * daysShare is how much of the free days are gone, from 0 to 100. They are
 * 30, counted back from the day they end.
 */
function daysShare(usage: BillingUsage): number {
  const left = (new Date(usage.free_ends_at).getTime() - Date.now()) / 86_400_000;

  return Math.min(Math.max(((30 - left) / 30) * 100, 0), 100);
}

/*
 * FreeUsed draws how many of the free conversations are gone.
 */
function FreeUsed({ usage }: { usage: BillingUsage }) {
  const used = usage.free_conversations_used;
  const free = usage.free_conversations;

  return (
    <ProgressBar
      aria-label="Free conversations used"
      label="Free conversations"
      value={used}
      maxValue={free}
      valueLabel={`${used} of ${free} used`}
      description={
        usage.free_ended ? "Your free start is over." : `Free until they run out or ${day(usage.free_ends_at)}.`
      }
    />
  );
}

/*
 * customersNotice says what customers see while the dashboard is closed.
 * Only owners and admins can read billing, so for anyone else paused is
 * unknown and it says what always holds.
 */
function customersNotice(paused?: boolean): { title: string; description: string } {
  if (paused === undefined) {
    return { title: "Customers can still write to you", description: "Their messages wait in your inbox." };
  }

  return paused
    ? {
        title: "Your AI agent stopped answering",
        description: "Customers can still write to you, and their messages wait in your inbox.",
      }
    : { title: "Your customers notice nothing", description: "Messenger, AI agent and automations keep running." };
}

/*
 * CardGatePanel is the screen over the dashboard while the workspace
 * waits for a card.
 */
export function CardGatePanel() {
  const account = useAccount();
  const name = account.workspace.name;
  const workspace = account.workspace.id;
  const canAdd = useCanAddCard(workspace);
  const { data: usage } = useQuery({ ...billingUsageQuery(workspace), enabled: canAdd });
  const { data: billing } = useQuery({ ...billingQuery(workspace), enabled: canAdd });
  const notice = customersNotice(billing ? billing.ai_paused_at !== null : undefined);
  const navigate = useNavigate();
  const why = cardReason(name, usage);

  return (
    <div role="alert" className="flex h-full min-w-0 flex-1 items-center justify-center overflow-y-auto p-6">
      <div className="flex w-full max-w-lg flex-col gap-5 rounded-3xl border border-border-button-default bg-background-secondary-default p-6">
        <div className="flex flex-col gap-1.5">
          <h1 className="text-title-3-semibold text-text-primary">
            {canAdd ? "Add a card to keep using dimmi" : "This workspace needs a card"}
          </h1>
          <p className="text-body-regular text-text-secondary">
            {canAdd ? `${why} Add a card to open the dashboard again.` : `${why} Ask an owner or admin to add a card.`}
          </p>
        </div>

        {usage ? <FreeUsed usage={usage} /> : null}

        <Notification
          status="information"
          title={notice.title}
          description={notice.description}
          dismissible={false}
          className="w-full"
        />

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
 * admins of a workspace without a card, once half its free
 * conversations or free days are gone: how many are left, and where to add
 * a card.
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

  const used = usage.free_conversations_used;
  const share = (used / usage.free_conversations) * 100;
  if (Math.max(share, daysShare(usage)) < 50) {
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
          ? "All used. Add a card now so your AI agent keeps answering."
          : `Free until they run out or ${day(usage.free_ends_at)}. Then add a card.`}
      </span>
    </Link>
  );
}
