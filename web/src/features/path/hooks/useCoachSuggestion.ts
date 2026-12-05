import { useMutation } from "@tanstack/react-query";

import { coachApi } from "../api/coachApi";
import { usePathStore } from "../stores/usePathStore";

/**
 * Asks the coach for one skill worth adding to the path. Skills the learner
 * said "not now" to are left out, so the next answer is a different one.
 */
export function useCoachSuggestion() {
  const declinedIdeaIds = usePathStore((s) => s.declinedIdeaIds);
  const mutation = useMutation({
    mutationFn: coachApi.suggest,
    // A failed call is shown in place, with a retry.
    meta: { skipErrorToast: true },
  });

  return {
    suggestion: mutation.data,
    ask: () => mutation.mutate(declinedIdeaIds),
    isAsking: mutation.isPending,
    error: mutation.error,
    clear: mutation.reset,
  };
}
