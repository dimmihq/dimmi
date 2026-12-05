/*
 * Where the team discusses the conversation in Slack: each channel a
 * discussion started in, when, and a link to its thread. Left out while
 * there is none.
 */
import { RiExternalLinkLine } from "@remixicon/react";
import { useQuery } from "@tanstack/react-query";

import { slackDiscussionsQuery } from "@/lib/api/slack-discussions";

import { ago } from "../conversations";
import { Row, Section } from "./rows";

export function SlackDiscussionsSection({ workspace, conversation }: { workspace: string; conversation: string }) {
  const { data: discussions = [] } = useQuery(slackDiscussionsQuery(workspace, conversation));

  if (discussions.length === 0) {
    return null;
  }

  return (
    <Section title="Slack discussions" count={discussions.length}>
      <dl className="flex w-full flex-col">
        {discussions.map((d) => (
          <Row key={d.url} label={<span className="truncate">{d.channel_name}</span>}>
            <a
              href={d.url}
              target="_blank"
              rel="noopener noreferrer"
              className="flex min-w-0 items-center gap-1 truncate text-text-primary outline-none hover:underline focus-visible:ring-2 focus-visible:ring-border-focus-ring"
            >
              <span className="truncate">Open in Slack</span>
              <RiExternalLinkLine aria-hidden className="size-3.5 shrink-0 text-foreground-icon-tertiary" />
            </a>
            <span className="ms-auto shrink-0 text-text-tertiary">{ago(d.started_at)}</span>
          </Row>
        ))}
      </dl>
    </Section>
  );
}
