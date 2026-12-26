import { useRouter } from "expo-router";

import { picking } from "@/lib/picker";
import { useStore } from "@/lib/store";
import { Group, Row, TwoLines } from "@/ui/group";
import { Icon } from "@/ui/icon";
import { Sheet } from "@/ui/sheet";
import { Text } from "@/ui/text";

/*
 * PickScreen lists choices, as many as fit, and closes on the first tap.
 */
export default function PickScreen() {
  const router = useRouter();
  const current = useStore(picking);

  return (
    <Sheet title={current?.title ?? ""} scroll>
      {current?.choices.length === 0 ? (
        <Text color="text2" style={{ textAlign: "center", paddingVertical: 32 }}>
          Nothing to choose from.
        </Text>
      ) : null}
      <Group>
        {(current?.choices ?? []).map((choice) => (
          <Row
            key={choice.key}
            chevron={false}
            selected={choice.selected}
            accessibilityLabel={choice.label}
            onPress={() => {
              router.back();
              current?.onPick(choice.key);
            }}
            end={choice.selected ? <Icon name="check-line" color="accent" /> : null}
          >
            {choice.mark}
            <TwoLines title={choice.label} detail={choice.detail} />
          </Row>
        ))}
      </Group>
    </Sheet>
  );
}
