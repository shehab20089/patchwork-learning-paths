import { useMutation, useQueryClient } from "@tanstack/react-query";

import { coachApi } from "../api/coachApi";
import { pathQueries } from "../api/queryKeys";
import type { Resource } from "../api/types";
import { usePathStore } from "../stores/usePathStore";
import { linksToLeaveOut, otherLinksOutcome } from "../utils/otherLinks";

/**
 * Asks the coach for other links than the ones the learner already got for a
 * module. Go leaves those out of the new search.
 *
 * Only pages the AI coach found take the place of the links on screen. When
 * the search finds nothing new, or the AI coach fails, the links the learner
 * has stay, and this hook says what happened.
 */
export function useFindOtherResources(skillId: number) {
  const queryClient = useQueryClient();
  const shownBefore = usePathStore((s) => s.shownLinks[skillId]);
  const rememberLinks = usePathStore((s) => s.rememberLinks);

  const mutation = useMutation({
    mutationFn: (leaveOut: string[]) => coachApi.findResources(skillId, leaveOut),
    onSuccess: (answer, leaveOut) => {
      if (otherLinksOutcome(answer) !== "found") return;
      // The links on screen are replaced now, so they have to be remembered.
      rememberLinks(skillId, leaveOut);
      queryClient.setQueryData(pathQueries.resources(skillId).queryKey, answer);
    },
    // A failed call is shown in place. The button is the retry.
    meta: { skipErrorToast: true },
  });

  const answer = mutation.data;
  return {
    findOther: (onScreen: Resource[]) =>
      mutation.mutate(
        linksToLeaveOut(
          shownBefore ?? [],
          onScreen.map((resource) => resource.url),
        ),
      ),
    isFindingOther: mutation.isPending,
    /** How the last search for other links ended. Null before the first one. */
    outcome: answer ? otherLinksOutcome(answer) : null,
    /** Why the AI coach did not answer, when it did not. */
    problem: answer?.problem ?? null,
    error: mutation.error,
  };
}
