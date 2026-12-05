import { useQuery } from "@tanstack/react-query";

import { profileQueries } from "../api/queryKeys";

/** The saved profile of the learner. */
export function useProfile() {
  const query = useQuery(profileQueries.detail());

  return {
    profile: query.data,
    isLoading: query.isLoading,
    error: query.error,
    refetch: query.refetch,
  };
}
