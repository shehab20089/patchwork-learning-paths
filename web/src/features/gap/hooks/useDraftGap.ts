import { keepPreviousData, useQuery } from "@tanstack/react-query";

import type { ProfileBody } from "@/features/profile";
import { useDebounce } from "@/hooks/useDebounce";

import { gapQueries } from "../api/queryKeys";

/**
 * Asks Go for the gap of a profile that is still being edited, a moment
 * after the learner stops editing. Nothing is saved.
 */
export function useDraftGap(draft: ProfileBody) {
  // The draft is a new object on every render: its text is what is compared.
  const draftText = useDebounce(JSON.stringify(draft));
  const body = JSON.parse(draftText) as ProfileBody;
  const hasGoal = body.goal !== null;

  const query = useQuery({
    ...gapQueries.draft(body),
    enabled: hasGoal,
    placeholderData: keepPreviousData,
    // A draft can be wrong for a moment. The preview says so in place.
    meta: { skipErrorToast: true },
  });

  return {
    missing: hasGoal ? (query.data?.missing ?? []) : [],
    have: hasGoal ? (query.data?.have ?? []) : [],
    /** Rough hours for all missing skills together, as Go adds them up. */
    hours: hasGoal ? (query.data?.hours ?? 0) : 0,
    hasGoal,
    isLoading: query.isLoading,
    error: hasGoal ? query.error : null,
  };
}
