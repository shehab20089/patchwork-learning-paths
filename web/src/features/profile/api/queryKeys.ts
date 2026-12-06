import { keepPreviousData, queryOptions } from "@tanstack/react-query";

import { learnerKeys } from "@/lib/reactQuery/learnerKeys";

import { profileApi } from "./profileApi";
import type { ProfileBody } from "./types";

export const profileKeys = {
  all: [...learnerKeys.all, "profile"] as const,
  detail: () => [...profileKeys.all, "detail"] as const,
  previews: () => [...profileKeys.all, "preview"] as const,
  preview: (body: ProfileBody) => [...profileKeys.previews(), body] as const,
  /** The catalog is the same for everyone, so it is not under the learner. */
  goalTemplates: () => ["goal-templates"] as const,
  goalFitLists: () => [...profileKeys.goalTemplates(), "compare"] as const,
  /** Depends only on the skills, so it is not under the learner either. */
  goalFits: (skillIds: number[]) => [...profileKeys.goalFitLists(), skillIds] as const,
};

export const profileQueries = {
  detail: () =>
    queryOptions({
      queryKey: profileKeys.detail(),
      queryFn: profileApi.get,
    }),
  preview: (body: ProfileBody) =>
    queryOptions({
      queryKey: profileKeys.preview(body),
      queryFn: () => profileApi.preview(body),
      // One entry per draft: drop old drafts soon.
      gcTime: 60_000,
    }),
  goalTemplates: () =>
    queryOptions({
      queryKey: profileKeys.goalTemplates(),
      queryFn: profileApi.getGoalTemplates,
      staleTime: Infinity,
    }),
  goalFits: (skillIds: number[]) =>
    queryOptions({
      queryKey: profileKeys.goalFits(skillIds),
      queryFn: () => profileApi.compareGoals(skillIds),
      // The same skills always give the same answer.
      staleTime: Infinity,
      // While the learner changes their skills, the numbers of before stay.
      placeholderData: keepPreviousData,
      // The goals can be picked without these numbers: a failure shows no notice.
      meta: { skipErrorToast: true },
    }),
};
