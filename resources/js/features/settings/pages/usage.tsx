/*
 * What the workspace used so far this month and what it comes to,
 * counted by the published rules and priced on the workspace's price
 * book, in its currency. The month is invoiced on the 1st; until then
 * this is the running estimate. The plan is charged for the month ahead,
 * so it is shown apart.
 */
import { useQuery } from "@tanstack/react-query";

import { billingUsageQuery, formatMoney, formatMonth } from "@/lib/api/billing";
import { ApiError } from "@/lib/api/client";

import { BillingLines } from "../billing-lines";
import { Empty, Row, Section, SettingsPage } from "../layout";
import { failureText } from "../teams";
import { useAccount } from "../use-account";

function invoicedOn(periodEnd: string): string {
  return new Intl.DateTimeFormat(undefined, { day: "numeric", month: "long", timeZone: "UTC" }).format(
    new Date(periodEnd),
  );
}

export function UsageSettings() {
  const workspace = useAccount().workspace.id;
  const { data, error } = useQuery(billingUsageQuery(workspace));

  if (error) {
    const unavailable = error instanceof ApiError && error.code === "billing_unavailable";

    return (
      <SettingsPage title="Usage">
        <Section title="This month">
          <Empty>{unavailable ? "Billing isn't set up on this server." : failureText(error)}</Empty>
        </Section>
      </SettingsPage>
    );
  }

  if (!data) {
    return (
      <SettingsPage title="Usage">
        <Section title="This month" loading rows={3} />
        <Section title="So far" loading rows={4} />
      </SettingsPage>
    );
  }

  const counts = data.counts;
  const ai = counts.ai_conversations + counts.ai_on_own_key;

  return (
    <SettingsPage
      title="Usage"
      description={`${formatMonth(data.period_start)} so far: ${formatMoney(data.total_minor, data.currency)}. Invoiced on ${invoicedOn(data.period_end)}.`}
    >
      <Section title="This month" description="Counted by the rules on the pricing page.">
        <Row
          label="AI conversations"
          description={
            counts.ai_on_own_key > 0
              ? `${counts.ai_on_own_key.toLocaleString()} on your own model key, at the human rate`
              : undefined
          }
        >
          <span className="text-body-regular text-text-primary tabular-nums">{ai.toLocaleString()}</span>
        </Row>
        <Row label="Human conversations">
          <span className="text-body-regular text-text-primary tabular-nums">
            {counts.human_conversations.toLocaleString()}
          </span>
        </Row>
        {counts.extra_ai_units > 0 ? (
          <Row
            label="Long AI threads"
            description="Every 10 AI replies or 10¢ of AI use in one thread count as one more."
          >
            <span className="text-body-regular text-text-primary tabular-nums">
              {counts.extra_ai_units.toLocaleString()}
            </span>
          </Row>
        ) : null}
        <Row label="Operator and simulation runs" description="Spend AI credits.">
          <span className="text-body-regular text-text-primary tabular-nums">
            {counts.credit_runs.toLocaleString()}
          </span>
        </Row>
        <Row label="Broadcast and series emails">
          <span className="text-body-regular text-text-primary tabular-nums">{counts.emails.toLocaleString()}</span>
        </Row>
      </Section>
      {data.free_ended ? (
        <Section
          title="Your plan"
          description={`${formatMoney(data.plan_amount_minor, data.currency)} a month, charged on the 1st for the month ahead.`}
        >
          <Row label="Included conversations" description="AI and human. Past these, you pay per conversation.">
            <span className="text-body-regular text-text-primary tabular-nums">
              {data.included_conversations_used.toLocaleString()} of {data.included_conversations.toLocaleString()}
            </span>
          </Row>
          <Row label="Tutorial videos" description="New recordings count too. Past these, each video has a price.">
            <span className="text-body-regular text-text-primary tabular-nums">
              {counts.videos.toLocaleString()} of {data.included_videos.toLocaleString()}
            </span>
          </Row>
        </Section>
      ) : (
        <Section
          title="Free start"
          description={`Free until these run out or ${invoicedOn(data.free_ends_at)}, whichever comes first. Then the plan is ${formatMoney(data.plan_amount_minor, data.currency)} a month.`}
        >
          <Row label="Conversations">
            <span className="text-body-regular text-text-primary tabular-nums">
              {data.free_conversations_used.toLocaleString()} of {data.free_conversations.toLocaleString()}
            </span>
          </Row>
          <Row label="Tutorial videos this month" description="Free once. To make more, add a card.">
            <span className="text-body-regular text-text-primary tabular-nums">
              {counts.videos.toLocaleString()} of {data.included_videos.toLocaleString()}
            </span>
          </Row>
        </Section>
      )}
      <Section title="So far" description="What this month comes to on top of the plan, if it ended now.">
        {data.lines.length === 0 ? (
          <Empty>Nothing to pay yet this month.</Empty>
        ) : (
          <BillingLines
            lines={data.lines}
            currency={data.currency}
            totalLabel="Total so far"
            totalMinor={data.total_minor}
          />
        )}
      </Section>
    </SettingsPage>
  );
}
