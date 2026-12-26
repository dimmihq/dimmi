/*
 * Voice calls in the messenger: whether visitors can call the AI agent,
 * and the voice it speaks with. A workspace that can't offer calls sees
 * why: on the cloud it has no card on file or dimmi blocked its calls,
 * and an install of one's own has no voice key.
 */
import { Link } from "@tanstack/react-router";

import { Choice, Toggle } from "../controls";
import { Row, Section } from "../layout";
import { labelled, type TabProps } from "./parts";

const voices = labelled({ warm: "Warm", bright: "Bright", calm: "Calm", deep: "Deep" });

const missing = {
  card: "Calls cost money from the first minute, so add a card before you turn them on.",
  blocked: "Calls are turned off for this workspace. Contact dimmi support to ask about them.",
  key: "Add a Google or OpenAI key in AI providers to offer calls.",
};

export function CallsSection({ value, set, locked, cloud }: TabProps & { cloud: boolean }) {
  if (value.calls_need_card) {
    return (
      <Section title="Calls">
        <Row label="Voice calls" description={missing.card}>
          <Link
            to="/d/settings/$section"
            params={{ section: "billing" }}
            className="text-body-regular text-text-primary underline outline-none focus-visible:ring-2 focus-visible:ring-border-focus-ring"
          >
            Add a card
          </Link>
          <Toggle label="Voice calls" on={false} disabled onChange={() => undefined} />
        </Row>
      </Section>
    );
  }

  if (!value.calls_available) {
    return (
      <Section title="Calls">
        <Row label="Voice calls" description={cloud ? missing.blocked : missing.key}>
          <Toggle label="Voice calls" on={false} disabled onChange={() => undefined} />
        </Row>
      </Section>
    );
  }

  return (
    <Section title="Calls">
      <Row
        label="Voice calls"
        description="Visitors talk to your AI agent from the messenger. If it hands over, an online teammate can pick up. You pay for the minutes at cost, about 2 cents each."
      >
        <Toggle
          label="Voice calls"
          on={value.calls_enabled}
          disabled={locked}
          onChange={(calls_enabled) => set({ calls_enabled })}
        />
      </Row>
      <Row label="Voice">
        <Choice
          label="Voice"
          options={voices.options}
          value={voices.label(value.calls_voice)}
          disabled={locked}
          onChange={(label) => set({ calls_voice: voices.value(label) })}
        />
      </Row>
    </Section>
  );
}
