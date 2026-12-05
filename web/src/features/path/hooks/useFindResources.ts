import { useQuery } from "@tanstack/react-query";

import { pathQueries } from "../api/queryKeys";

/**
 * Places on the web to learn a module from. They are looked for only when
 * the learner asks, and then kept, so they are still there when the module is
 * opened again. Asking again is the retry.
 */
export function useFindResources(skillId: number) {
  const query = useQuery({
    ...pathQueries.resources(skillId),
    enabled: false,
    // A failed call is shown in place, with a retry.
    meta: { skipErrorToast: true },
  });

  return {
    found: query.data,
    find: () => void query.refetch(),
    isFinding: query.isFetching,
    error: query.error,
  };
}
