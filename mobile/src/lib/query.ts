/*
 * The app's cache of what the server returned. Realtime keeps it current,
 * and coming back to the app or to a connection refetches what is shown.
 */
import { QueryClient } from "@tanstack/react-query";

import { ApiError } from "./api/client";

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 15_000,
      gcTime: 30 * 60_000,
      retry: (count, error) =>
        error instanceof ApiError && error.status >= 400 && error.status < 500 ? false : count < 2,
    },
  },
});
