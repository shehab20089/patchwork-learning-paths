import { keepPreviousData, useQuery } from "@tanstack/react-query";

import { useDebounce } from "@/hooks/useDebounce";

import { profileQueries } from "../api/queryKeys";
import type { ProfileBody } from "../api/types";
import { toChangeSummary } from "../utils/changeSummary";
import { isPreviewCurrent } from "../utils/isPreviewCurrent";

/**
 * Asks Go what the draft of a profile would do to the path, a moment after
 * the learner stops editing. Nothing is saved. `isCurrent` says whether the
 * answer on screen is the one for the draft as it stands now.
 */
export function useProfilePreview(draft: ProfileBody) {
  // The draft is a new object on every render: its text is what is compared.
  const draftText = JSON.stringify(draft);
  const askedText = useDebounce(draftText);
  const body = JSON.parse(askedText) as ProfileBody;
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
    isCurrent: isPreviewCurrent({
      draftText,
      askedText,
      hasGoal,
      isFetching: query.isFetching,
      isPlaceholderData: query.isPlaceholderData,
    }),
    isLoading: query.isLoading,
    error: hasGoal ? query.error : null,
  };
}
