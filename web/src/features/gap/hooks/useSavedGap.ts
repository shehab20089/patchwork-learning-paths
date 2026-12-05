import { useQuery } from "@tanstack/react-query";

import { gapQueries } from "../api/queryKeys";

/** The gap of the saved profile: what the goal needs and the learner does not have. */
export function useSavedGap() {
  const query = useQuery(gapQueries.saved());

  return {
    gap: query.data,
    isLoading: query.isLoading,
    error: query.error,
    refetch: query.refetch,
  };
}
