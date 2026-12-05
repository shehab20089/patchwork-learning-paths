import { queryOptions } from "@tanstack/react-query";

import { skillsApi } from "./skillsApi";

export const skillsKeys = {
  all: ["skills"] as const,
  searches: () => [...skillsKeys.all, "search"] as const,
  search: (search: string) => [...skillsKeys.searches(), search] as const,
};

export const skillsQueries = {
  search: (search: string) =>
    queryOptions({
      queryKey: skillsKeys.search(search),
      queryFn: () => skillsApi.search(search),
      // The skill graph does not change while the app runs.
      staleTime: Infinity,
    }),
};
