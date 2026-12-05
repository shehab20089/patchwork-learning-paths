import { keepPreviousData, useQuery } from "@tanstack/react-query";

import { gapQueries } from "../api/queryKeys";

/**
 * The gap of the saved profile: what the goal needs and the learner does not
 * have. `skippedIds` are the missing skills the learner left out. Go answers
 * with the hours of the list without them, so nothing is added up here.
 */
export function useSavedGap(skippedIds: number[] = []) {
  // The same skills in another order are the same question.
  const skip = skippedIds.toSorted((a, b) => a - b);
  const query = useQuery({
    ...gapQueries.saved(skip),
    // The list stays on screen while Go works out the new hours.
    placeholderData: keepPreviousData,
  });

  return {
    gap: query.data,
    isLoading: query.isLoading,
    error: query.error,
    refetch: query.refetch,
  };
}
