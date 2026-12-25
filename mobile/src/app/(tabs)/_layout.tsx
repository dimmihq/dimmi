import { Tabs } from "expo-router";
import { Pressable, StyleSheet, View } from "react-native";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { Icon, type IconName } from "@/ui/icon";
import { Text } from "@/ui/text";
import { useColors } from "@/ui/theme";

const tabs: Record<string, { label: string; icon: IconName; chosen: IconName }> = {
  inbox: { label: "Inbox", icon: "inbox-line", chosen: "inbox-fill" },
  operator: { label: "Operator", icon: "sparkling-2-line", chosen: "sparkling-2-fill" },
  you: { label: "You", icon: "user-3-line", chosen: "user-3-fill" },
};

type BarProps = Parameters<NonNullable<React.ComponentProps<typeof Tabs>["tabBar"]>>[0];

/*
 * TabBar is flat and edge to edge, like the rest of the app's bars.
 */
function TabBar({ state, emitter, navigateToTab }: BarProps) {
  const colors = useColors();
  const { bottom } = useSafeAreaInsets();

  return (
    <View
      role="tablist"
      style={[styles.bar, { paddingBottom: bottom, backgroundColor: colors.card, borderTopColor: colors.line }]}
    >
      {state.routes.map((route, at) => {
        const tab = tabs[route.name];
        const on = state.index === at;
        if (!tab) {
          return null;
        }
        const press = () => {
          const event = emitter.emit({ type: "tabPress", target: route.key, canPreventDefault: true });
          if (!on && !event.defaultPrevented) {
            navigateToTab(route.key);
          }
        };

        return (
          <Pressable
            key={route.key}
            role="tab"
            accessibilityLabel={tab.label}
            accessibilityState={{ selected: on }}
            onPress={press}
            style={styles.tab}
          >
            <Icon name={on ? tab.chosen : tab.icon} size={25} color={on ? "accent" : "text2"} />
            <Text size={11} weight={500} color={on ? "accent" : "text2"} maxFontSizeMultiplier={1.2}>
              {tab.label}
            </Text>
          </Pressable>
        );
      })}
    </View>
  );
}

export default function TabsLayout() {
  const { ground } = useColors();

  return (
    <Tabs
      tabBar={(props) => <TabBar {...props} />}
      screenOptions={{ headerShown: false, sceneStyle: { backgroundColor: ground } }}
    >
      <Tabs.Screen name="inbox" />
      <Tabs.Screen name="operator" />
      <Tabs.Screen name="you" />
    </Tabs>
  );
}

const styles = StyleSheet.create({
  bar: { flexDirection: "row", borderTopWidth: StyleSheet.hairlineWidth, paddingTop: 3 },
  tab: { flex: 1, height: 50, alignItems: "center", justifyContent: "center", gap: 3 },
});
