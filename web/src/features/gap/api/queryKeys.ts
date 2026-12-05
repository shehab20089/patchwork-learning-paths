import { queryOptions } from "@tanstack/react-query";

import type { ProfileBody } from "@/features/profile";
import { learnerKeys } from "@/lib/reactQuery/learnerKeys";

import { gapApi } from "./gapApi";

export const gapKeys = {
  all: [...learnerKeys.all, "gap"] as const,
  saved: (skip: number[]) => [...gapKeys.all, "saved", skip] as const,
  drafts: () => [...gapKeys.all, "draft"] as const,
  draft: (body: ProfileBody) => [...gapKeys.drafts(), body] as const,
};

export const gapQueries = {
  saved: (skip: number[]) =>
    queryOptions({
      queryKey: gapKeys.saved(skip),
      queryFn: () => gapApi.getSaved(skip),
    }),
  draft: (body: ProfileBody) =>
    queryOptions({
      queryKey: gapKeys.draft(body),
      queryFn: () => gapApi.getDraft(body),
      // One entry per draft: drop old drafts soon.
      gcTime: 60_000,
    }),
};
