import type { SLAClock } from "@/lib/api/inbox";
import { dueOf } from "@/lib/time";
import { useNow } from "@/lib/use-now";
import { Row } from "./group";
import { Icon } from "./icon";
import { Text } from "./text";

/*
 * SLARow says what is promised next and how long is left, or nothing when
 * no clock runs.
 */
export function SLARow({ clock }: { clock: SLAClock | null }) {
  const due = dueOf(clock, useNow());
  if (!due) {
    return null;
  }
  const color = { calm: "text2", soon: "soon", late: "red" }[due.tone];

  return (
    <Row
      label="SLA"
      end={
        <>
          <Icon name="alarm-line" size={17} color={color} />
          <Text size={15} color={color}>
            {due.target} {due.text}
          </Text>
        </>
      }
    />
  );
}
