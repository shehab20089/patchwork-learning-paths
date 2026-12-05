import { queryOptions } from "@tanstack/react-query";

import { learnerKeys } from "@/lib/reactQuery/learnerKeys";

import { coachApi } from "./coachApi";
import { pathApi } from "./pathApi";

export const pathKeys = {
  all: [...learnerKeys.all, "path"] as const,
  view: () => [...pathKeys.all, "view"] as const,
  modules: () => [...pathKeys.all, "module"] as const,
  module: (skillId: number) => [...pathKeys.modules(), skillId] as const,
  explanations: () => [...learnerKeys.coach(), "explanation"] as const,
  explanation: (skillId: number) => [...pathKeys.explanations(), skillId] as const,
  resourceLists: () => [...learnerKeys.coach(), "resources"] as const,
  resources: (skillId: number) => [...pathKeys.resourceLists(), skillId] as const,
};

export const pathQueries = {
  view: () =>
    queryOptions({
      queryKey: pathKeys.view(),
      queryFn: pathApi.get,
    }),
  module: (skillId: number) =>
    queryOptions({
      queryKey: pathKeys.module(skillId),
      queryFn: () => pathApi.getModule(skillId),
    }),
  explanation: (skillId: number) =>
    queryOptions({
      queryKey: pathKeys.explanation(skillId),
      queryFn: () => coachApi.explainModule(skillId),
      // An explanation is asked for by hand and kept until the profile changes.
      staleTime: Infinity,
      retry: false,
    }),
  resources: (skillId: number) =>
    queryOptions({
      queryKey: pathKeys.resources(skillId),
      queryFn: () => coachApi.findResources(skillId),
      // Like an explanation: asked for by hand and kept until the profile changes.
      staleTime: Infinity,
      retry: false,
    }),
};
