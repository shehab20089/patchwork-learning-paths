import { queryOptions } from "@tanstack/react-query";

import { demoApi } from "./demoApi";

export const demoKeys = {
  all: ["demo"] as const,
  health: () => [...demoKeys.all, "health"] as const,
};

export const demoQueries = {
  health: () =>
    queryOptions({
      queryKey: demoKeys.health(),
      queryFn: demoApi.getHealth,
      staleTime: Infinity,
    }),
};
