import { useQuery } from "@tanstack/react-query";

import { profileQueries } from "../api/queryKeys";
import { fitsByTemplate, toCompareSkillIds } from "../utils/goalFits";

/**
 * How far each ready-made goal is for a learner with these skills, as Go
 * worked it out. The skills are the ones in the form, saved or not.
 */
export function useGoalFits(skills: { skillId: number }[]) {
  const query = useQuery(profileQueries.goalFits(toCompareSkillIds(skills)));
  // After a failure no numbers are on screen. Asking again is then a first
  // load, not old numbers that wait for new ones.
  const isAskingAgain = query.isPlaceholderData && query.errorUpdateCount > 0;

  return {
    /** By the id of the ready-made goal. Empty until the first answer, and when the call fails. */
    fits: fitsByTemplate(isAskingAgain ? undefined : query.data),
    /** The first answer is still on its way. */
    isLoading: query.isLoading || isAskingAgain,
    /** The numbers on screen belong to the skills of a moment ago. */
    isUpdating: query.isPlaceholderData && !isAskingAgain,
    /** Go could not be asked. The goals can still be picked, without numbers. */
    hasFailed: query.isError,
    /** Asks Go once more after a failure. */
    retry: () => void query.refetch(),
  };
}
