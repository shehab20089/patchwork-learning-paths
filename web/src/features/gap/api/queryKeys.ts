import { queryOptions } from "@tanstack/react-query";

import type { ProfileBody } from "@/features/profile";
import { learnerKeys } from "@/lib/reactQuery/learnerKeys";

import { gapApi } from "./gapApi";

export const gapKeys = {
  all: [...learnerKeys.all, "gap"] as const,
  saved: () => [...gapKeys.all, "saved"] as const,
  drafts: () => [...gapKeys.all, "draft"] as const,
  draft: (body: ProfileBody) => [...gapKeys.drafts(), body] as const,
};

export const gapQueries = {
  saved: () =>
    queryOptions({
      queryKey: gapKeys.saved(),
      queryFn: gapApi.getSaved,
    }),
  draft: (body: ProfileBody) =>
    queryOptions({
      queryKey: gapKeys.draft(body),
      queryFn: () => gapApi.getDraft(body),
      // One entry per draft: drop old drafts soon.
      gcTime: 60_000,
    }),
};
