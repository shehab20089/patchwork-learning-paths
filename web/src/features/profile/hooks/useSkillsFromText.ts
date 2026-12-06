import { useMutation } from "@tanstack/react-query";

import { profileApi } from "../api/profileApi";

/**
 * Asks the coach which skills a text shows. Nothing is cached: an answer
 * belongs to the text of one press, and it is gone when the learner closes
 * it. Asking again while an answer is on screen replaces it.
 */
export function useSkillsFromText() {
  const mutation = useMutation({
    mutationFn: profileApi.findSkillsInText,
    // A failed call is shown in place, with a retry.
    meta: { skipErrorToast: true },
  });

  return {
    findSkills: mutation.mutate,
    answer: mutation.data,
    /** The text the answer is for. */
    askedText: mutation.variables?.text,
    isReading: mutation.isPending,
    error: mutation.error,
    /** Forgets the answer. */
    clear: mutation.reset,
  };
}
