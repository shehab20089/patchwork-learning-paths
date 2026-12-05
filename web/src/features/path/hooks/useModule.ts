import { useQuery } from "@tanstack/react-query";

import { pathQueries } from "../api/queryKeys";

/** One module of the path with what to learn and its checks. */
export function useModule(skillId: number) {
  const query = useQuery(pathQueries.module(skillId));

  return {
    module: query.data,
    isLoading: query.isLoading,
    error: query.error,
    refetch: query.refetch,
  };
}
