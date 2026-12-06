/*
 * Operator in Slack: the public channel, such as #ask-dimmi, where it
 * answers anyone on the team, picked from the channels the workspace's
 * Slack installations can see. The pick waits in the page's draft like
 * every other Operator setting and is saved from the bar; saving has
 * the app join the channel. Teammates also reach Operator by direct
 * message and mentions on any Slack plan, and from Slack's agent
 * sidebar on paid plans.
 */
import { useQueries, useQuery } from "@tanstack/react-query";

import { Select, SelectItem } from "@/components/base/select/select";
import { integrationsQuery } from "@/lib/api/integrations";
import { slackPostablesQuery } from "@/lib/api/notification-destinations";

import { Row, Section } from "../layout";
import { channelKey, noChannel, pickOf, type SlackChannelDraft } from "../use-operator-slack-channel";

/*
 * SlackSection picks Operator's channel among the public channels of
 * every working Slack installation. Without one it is left out.
 */
export function SlackSection({
  workspace,
  canManage,
  draft,
}: {
  workspace: string;
  canManage: boolean;
  draft: SlackChannelDraft;
}) {
  const { data: integrations = [] } = useQuery(integrationsQuery(workspace));
  const slack = integrations.filter((i) => i.provider === "slack" && i.status === "active");
  const lists = useQueries({
    queries: slack.map((i) => ({ ...slackPostablesQuery(workspace, i.id), enabled: canManage })),
  });

  if (slack.length === 0) {
    return null;
  }

  const options = slack.flatMap((integration, index) =>
    (lists[index]?.data ?? [])
      .filter((channel) => !channel.is_private)
      .map((channel) => ({
        key: channelKey({ integration_id: integration.id, channel_id: channel.id }),
        label: slack.length > 1 ? `#${channel.name} (${integration.name})` : `#${channel.name}`,
      })),
  );
  const saved = pickOf(draft.saved);
  if (saved && draft.saved?.channel_name && !options.some((option) => option.key === channelKey(saved))) {
    options.push({ key: channelKey(saved), label: `#${draft.saved.channel_name}` });
  }

  return (
    <Section
      title="Slack"
      description="Teammates ask Operator by direct message or by mentioning the app in an internal channel, on any Slack plan. Slack's agent sidebar needs a paid Slack plan."
    >
      <Row
        label="Ask Operator channel"
        description="Anyone on the team can ask Operator in this public channel, like #ask-dimmi. The app joins it when you save."
      >
        <Select
          aria-label="Ask Operator channel"
          size="sm"
          isDisabled={!canManage}
          selectedKey={channelKey(draft.shown)}
          placeholder={lists.some((list) => list.isPending) ? "Loading channels" : "Pick a channel"}
          onSelectionChange={(id) => {
            if (id === null) {
              return;
            }

            const [integration_id, channel_id] = String(id).split("/");
            draft.change(id === noChannel || !integration_id || !channel_id ? null : { integration_id, channel_id });
          }}
          className="w-full sm:w-72"
          popoverPlacement="bottom end"
        >
          {[{ key: noChannel, label: "No channel" }, ...options].map((option) => (
            <SelectItem key={option.key} id={option.key} textValue={option.label}>
              {option.label}
            </SelectItem>
          ))}
        </Select>
      </Row>
    </Section>
  );
}
