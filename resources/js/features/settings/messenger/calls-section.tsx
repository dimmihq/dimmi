/*
 * Voice calls in the messenger: whether visitors can call the AI agent,
 * and the voice it speaks with. The provider's terms rule out sites for
 * children and medical advice, so turning calls on takes a confirmation,
 * asked once per messenger. An install without a voice to call with says
 * what is missing instead.
 */
import { Checkbox } from "@/components/base/checkbox/checkbox";

import { Choice, Toggle } from "../controls";
import { Row, Section } from "../layout";
import { labelled, type TabProps } from "./parts";

const voices = labelled({ warm: "Warm", bright: "Bright", calm: "Calm", deep: "Deep" });

export function CallsSection({ value, set, locked }: TabProps) {
  if (!value.calls_available) {
    return (
      <Section title="Calls">
        <Row label="Voice calls" description="Add a Gemini or OpenAI key to this install to offer calls.">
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
          disabled={locked || !value.calls_confirmed}
          onChange={(calls_enabled) => set({ calls_enabled })}
        />
      </Row>
      <Row label="Your site" description="The voice provider does not allow calls on these sites.">
        <Checkbox
          isSelected={value.calls_confirmed}
          isDisabled={locked || value.calls_enabled}
          onChange={(calls_confirmed) => set({ calls_confirmed })}
        >
          Not for under-18s, no medical advice
        </Checkbox>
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
