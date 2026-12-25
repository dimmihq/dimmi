import { endSession } from "@/lib/api/auth";
import { queryClient } from "@/lib/query";
import { signedOut } from "@/lib/session";

/*
 * logOut ends the session on the server and forgets everything here, also
 * when the server can't be reached.
 */
export async function logOut() {
  await endSession().catch(() => undefined);
  signedOut();
  queryClient.clear();
}
