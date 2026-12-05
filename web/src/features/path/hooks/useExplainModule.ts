import { useQuery } from "@tanstack/react-query";

import { pathQueries } from "../api/queryKeys";

/**
 * The coach's explanation of a module. It is fetched only when the learner
 * asks for it, and then kept, so it is still there when the module is opened
 * again. Asking again is the retry.
 */
export function useExplainModule(skillId: number) {
  const query = useQuery({
    ...pathQueries.explanation(skillId),
    enabled: false,
    // A failed call is shown in place, with a retry.
    meta: { skipErrorToast: true },
  });

  return {
    explanation: query.data,
    explain: () => void query.refetch(),
    isExplaining: query.isFetching,
    error: query.error,
  };
}
