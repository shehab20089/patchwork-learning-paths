import { useMutation, useQueryClient } from "@tanstack/react-query";

import { pathApi } from "../api/pathApi";
import { pathKeys } from "../api/queryKeys";

/**
 * Saves how many hours a week the learner studies. Go answers with the path,
 * which then says how many weeks the rest takes. 0 takes the pace away.
 */
export function useSetPace() {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: pathApi.setPace,
    onSuccess: (path) => {
      queryClient.setQueryData(pathKeys.view(), path);
    },
    // A failed save is shown next to the field, and the old pace stays.
    meta: { skipErrorToast: true },
  });
  // The call that runs now, or ran last, took the pace away.
  const isRemoval = mutation.variables === 0;

  return {
    setPace: mutation.mutate,
    isSaving: mutation.isPending && !isRemoval,
    isRemoving: mutation.isPending && isRemoval,
    /** Why the last call failed. Null when it worked, and while one runs. */
    error: mutation.error,
    /** The call that failed was the one that takes the pace away. */
    removalFailed: mutation.isError && isRemoval,
    /** Forgets the error of the last call, for when the learner starts again. */
    clearError: mutation.reset,
  };
}
