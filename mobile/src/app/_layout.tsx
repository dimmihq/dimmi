import { Inter_400Regular } from "@expo-google-fonts/inter/400Regular";
import { Inter_500Medium } from "@expo-google-fonts/inter/500Medium";
import { Inter_600SemiBold } from "@expo-google-fonts/inter/600SemiBold";
import { Inter_700Bold } from "@expo-google-fonts/inter/700Bold";
import { QueryClientProvider } from "@tanstack/react-query";
import { useFonts } from "expo-font";
import { Stack } from "expo-router";
import * as SplashScreen from "expo-splash-screen";
import { StatusBar } from "expo-status-bar";
import { useEffect } from "react";
import { GestureHandlerRootView } from "react-native-gesture-handler";
import { KeyboardProvider } from "react-native-keyboard-controller";

import { CallBar, Calls, UnderBar } from "@/features/calls/calls";
import { desk } from "@/features/calls/desk";
import { WorkspaceUpdates } from "@/features/workspace-updates";
import { queryClient } from "@/lib/query";
import { useConnection } from "@/lib/realtime";
import { useSession } from "@/lib/session";
import { useStore } from "@/lib/store";
import { sheetOptions } from "@/ui/sheet";
import { useColors, useScheme } from "@/ui/theme";
import { ToastHost } from "@/ui/toast";

void SplashScreen.preventAutoHideAsync();

/*
 * RootLayout decides which screens exist: signing in, choosing a
 * workspace, or the app itself. Signing out anywhere falls back to the
 * first.
 */
export default function RootLayout() {
  const colors = useColors();
  const scheme = useScheme();
  const { server, signedIn, workspace } = useSession();
  const { current, ringing } = useStore(desk);
  const [ready, failed] = useFonts({ Inter_400Regular, Inter_500Medium, Inter_600SemiBold, Inter_700Bold });
  useConnection(server, signedIn);

  useEffect(() => {
    if (ready || failed) {
      SplashScreen.hide();
    }
  }, [ready, failed]);

  if (!ready && !failed) {
    return null;
  }
  const working = signedIn && workspace !== null;
  // The clock and battery. An iPhone asks each screen, so the screens are told too.
  const bar = scheme === "dark" || current || ringing.length > 0 ? "light" : "dark";

  return (
    <GestureHandlerRootView style={{ flex: 1, backgroundColor: colors.ground }}>
      <KeyboardProvider>
        <QueryClientProvider client={queryClient}>
          <StatusBar style={bar} />
          {working ? <WorkspaceUpdates key={workspace} workspace={workspace} /> : null}
          {working ? <CallBar /> : null}
          <UnderBar>
            <Stack
              screenOptions={{
                headerShown: false,
                statusBarStyle: bar,
                contentStyle: { backgroundColor: colors.ground },
              }}
            >
              <Stack.Screen name="index" options={{ animation: "none" }} />
              <Stack.Protected guard={!signedIn}>
                <Stack.Screen name="login" options={{ animation: "fade" }} />
                <Stack.Screen name="email" />
                <Stack.Screen name="password" />
                <Stack.Screen name="two-factor" />
                <Stack.Screen name="server" options={sheetOptions(colors)} />
              </Stack.Protected>
              <Stack.Protected guard={signedIn && !working}>
                <Stack.Screen name="choose-workspace" options={{ animation: "fade" }} />
              </Stack.Protected>
              <Stack.Protected guard={working}>
                <Stack.Screen name="(tabs)" options={{ animation: "fade" }} />
                <Stack.Screen name="conversation/[id]" />
                <Stack.Screen name="ticket/[id]" />
                <Stack.Screen name="details/[id]" options={sheetOptions(colors)} />
                <Stack.Screen name="operator/[id]" options={sheetOptions(colors, [0.92])} />
                <Stack.Screen name="saved-replies" options={sheetOptions(colors, [0.6, 0.92])} />
                <Stack.Screen name="workspaces" options={sheetOptions(colors, [0.5, 0.92])} />
                <Stack.Screen name="report" options={sheetOptions(colors, [0.92])} />
                <Stack.Screen name="pick" options={sheetOptions(colors, [0.5, 0.92])} />
              </Stack.Protected>
            </Stack>
          </UnderBar>
          <ToastHost />
          {working ? <Calls workspace={workspace} /> : null}
        </QueryClientProvider>
      </KeyboardProvider>
    </GestureHandlerRootView>
  );
}
