import { router } from "expo-router";
import { useEffect } from "react";

import { useSession } from "@/lib/session";

/*
 * Start sends the person where they belong when the app opens, and again
 * whenever signing in or out takes away the screen they were on. A focus
 * effect, and so Redirect, doesn't run when the layout falls back to this
 * screen on its own, and the screens that signing in brings exist only
 * once the layout has rendered, so it goes a moment later.
 */
export default function Start() {
  const { signedIn, workspace } = useSession();
  const destination = !signedIn ? "/login" : workspace ? "/inbox" : "/choose-workspace";

  useEffect(() => {
    const timer = setTimeout(() => router.replace(destination), 0);

    return () => clearTimeout(timer);
  }, [destination]);

  return null;
}
