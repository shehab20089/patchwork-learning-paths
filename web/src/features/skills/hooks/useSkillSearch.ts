import { keepPreviousData, useQuery } from "@tanstack/react-query";

import { useDebounce } from "@/hooks/useDebounce";

import { skillsQueries } from "../api/queryKeys";
import { selectMatches } from "../utils/selectMatches";

/** Finds skills in the skill graph while the learner types. */
export function useSkillSearch(search: string, excludeIds: number[]) {
  const debouncedSearch = useDebounce(search.trim(), 200);
  const query = useQuery({
    ...skillsQueries.search(debouncedSearch),
    placeholderData: keepPreviousData,
  });

  return {
    matches: selectMatches(query.data ?? [], excludeIds),
    isLoading: query.isLoading,
    error: query.error,
  };
}
