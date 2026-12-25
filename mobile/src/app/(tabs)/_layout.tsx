import { Tabs } from "expo-router";
import { useEffect } from "react";
import { Easing, Platform, Pressable, StyleSheet, View } from "react-native";
import Animated, {
  useAnimatedStyle,
  useReducedMotion,
  useSharedValue,
  withSpring,
  withTiming,
} from "react-native-reanimated";
import { useSafeAreaInsets } from "react-native-safe-area-context";

import { Icon, type IconName } from "@/ui/icon";
import { Text } from "@/ui/text";
import { useColors } from "@/ui/theme";

const tabs: Record<string, { label: string; icon: IconName; chosen: IconName }> = {
  inbox: { label: "Inbox", icon: "inbox-line", chosen: "inbox-fill" },
  operator: { label: "Operator", icon: "sparkling-2-line", chosen: "sparkling-2-fill" },
  you: { label: "You", icon: "user-3-line", chosen: "user-3-fill" },
};

type ScreenOptions = Exclude<
  NonNullable<React.ComponentProps<typeof Tabs>["screenOptions"]>,
  (...args: never[]) => unknown
>;

/*
 * between carries one tab into the next. On an iPhone the two slide a
 * little way toward the tab that was tapped while they fade across each
 * other. On Android the old one fades out before the new one grows into
 * place, which is Material's own way from tab to tab. A person who asked
 * their phone for less motion gets a plain fade.
 */
function between(still: boolean): ScreenOptions {
  const android = Platform.OS === "android";

  return {
    transitionSpec: {
      animation: "timing",
      config: { duration: still ? 120 : 260, easing: Easing.bezier(0.2, 0, 0, 1) },
    },
    sceneStyleInterpolator: ({ current: { progress } }) => {
      const gone = android && !still ? 0.35 : 0.8;
      const opacity = progress.interpolate({
        inputRange: [-gone, 0, gone],
        outputRange: [0, 1, 0],
        extrapolate: "clamp",
      });
      if (still) {
        return { sceneStyle: { opacity } };
      }
      const move = android
        ? { scale: progress.interpolate({ inputRange: [-1, 0, 1], outputRange: [0.94, 1, 0.94] }) }
        : { translateX: progress.interpolate({ inputRange: [-1, 0, 1], outputRange: [-44, 0, 44] }) };

      return { sceneStyle: { opacity, transform: [move] } };
    },
  };
}

type BarProps = Parameters<NonNullable<React.ComponentProps<typeof Tabs>["tabBar"]>>[0];

/*
 * TabIcon fills in when its tab is chosen, with a small spring.
 */
function TabIcon({ tab, on }: { tab: (typeof tabs)[string]; on: boolean }) {
  const still = useReducedMotion();
  const filled = useSharedValue(on ? 1 : 0);
  const size = useSharedValue(1);
  useEffect(() => {
    filled.value = withTiming(on ? 1 : 0, { duration: 160 });
    if (on && !still) {
      size.value = 0.82;
      size.value = withSpring(1, { duration: 420, dampingRatio: 0.55 });
    }
  }, [on, still, filled, size]);
  const grow = useAnimatedStyle(() => ({ transform: [{ scale: size.value }] }));
  const line = useAnimatedStyle(() => ({ opacity: 1 - filled.value }));
  const fill = useAnimatedStyle(() => ({ opacity: filled.value }));

  return (
    <Animated.View style={grow}>
      <Animated.View style={line}>
        <Icon name={tab.icon} size={25} color="text2" />
      </Animated.View>
      <Animated.View style={[StyleSheet.absoluteFill, fill]}>
        <Icon name={tab.chosen} size={25} color="accent" />
      </Animated.View>
    </Animated.View>
  );
}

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
            <TabIcon tab={tab} on={on} />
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
  const still = useReducedMotion();

  return (
    <Tabs
      tabBar={(props) => <TabBar {...props} />}
      screenOptions={{
        headerShown: false,
        sceneStyle: { backgroundColor: ground },
        // Drawn ahead, so the first visit to a tab has something to slide in.
        lazy: false,
        animation: "shift",
        ...between(still),
      }}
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
