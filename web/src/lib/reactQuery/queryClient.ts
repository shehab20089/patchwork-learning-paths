import { MutationCache, QueryCache, QueryClient } from "@tanstack/react-query";

import { notifyError, notifySuccess } from "@/lib/notify";
import { getErrorMessage } from "@/utils/getErrorMessage";

declare module "@tanstack/react-query" {
  interface Register {
    queryMeta: { skipErrorToast?: boolean };
    mutationMeta: { successMessage?: string; skipErrorToast?: boolean };
  }
}

/**
 * One client for the whole app. A failed call shows a notice from here, so
 * hooks and components do not each handle errors. A query or mutation that
 * shows its own error in place opts out with meta.skipErrorToast.
 */
export const queryClient = new QueryClient({
  queryCache: new QueryCache({
    onError: (error, query) => {
      if (!query.meta?.skipErrorToast) notifyError(getErrorMessage(error));
    },
  }),
  mutationCache: new MutationCache({
    onError: (error, _variables, _context, mutation) => {
      if (!mutation.meta?.skipErrorToast) notifyError(getErrorMessage(error));
    },
    // Success notices are opt-in: pass meta: { successMessage } on the mutation.
    onSuccess: (_data, _variables, _context, mutation) => {
      if (mutation.meta?.successMessage) notifySuccess(mutation.meta.successMessage);
    },
  }),
  defaultOptions: {
    queries: { staleTime: 30_000, retry: 1, refetchOnWindowFocus: false },
  },
});
