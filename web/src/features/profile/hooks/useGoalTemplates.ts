import { useQuery } from "@tanstack/react-query";

import { profileQueries } from "../api/queryKeys";

/** The ready-made goals of the catalog. */
export function useGoalTemplates() {
  const query = useQuery(profileQueries.goalTemplates());

  return {
    templates: query.data ?? [],
    isLoading: query.isLoading,
    error: query.error,
  };
}
