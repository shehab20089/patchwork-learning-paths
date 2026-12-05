import { keepPreviousData, useQuery } from "@tanstack/react-query";

import { useDebounce } from "@/hooks/useDebounce";

import { profileQueries } from "../api/queryKeys";
import type { ProfileBody } from "../api/types";
import { toChangeSummary } from "../utils/changeSummary";

/**
 * Asks Go what the draft of a profile would do to the path, a moment after
 * the learner stops editing. Nothing is saved.
 */
export function useProfilePreview(draft: ProfileBody) {
  // The draft is a new object on every render: its text is what is compared.
  const draftText = useDebounce(JSON.stringify(draft));
  const body = JSON.parse(draftText) as ProfileBody;
  const hasGoal = body.goal !== null;

  const query = useQuery({
    ...profileQueries.preview(body),
    enabled: hasGoal,
    placeholderData: keepPreviousData,
    // A draft can be wrong for a moment. The preview says so in place.
    meta: { skipErrorToast: true },
  });

  return {
    ...toChangeSummary(hasGoal ? query.data : undefined),
    hasGoal,
    isLoading: query.isLoading,
    error: hasGoal ? query.error : null,
  };
}
