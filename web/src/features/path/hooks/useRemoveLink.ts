import { useMutation, useQueryClient } from "@tanstack/react-query";

import { pathApi } from "../api/pathApi";
import { pathKeys } from "../api/queryKeys";

/** Takes the link off one check of a module. Go answers with the module. */
export function useRemoveLink(skillId: number) {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: (number: number) => pathApi.removeLink({ skillId, number }),
    onSuccess: (module) => {
      queryClient.setQueryData(pathKeys.module(skillId), module);
      // The path lists every link. It is fetched again, and nobody waits for it.
      void queryClient.invalidateQueries({ queryKey: pathKeys.view() });
    },
    // A failure is shown in the form, and the link stays.
    meta: { skipErrorToast: true },
  });

  return {
    removeLink: mutation.mutate,
    isRemoving: mutation.isPending,
    /** Why the last call failed. Null when it worked, and while one runs. */
    error: mutation.error,
    /** Forgets the error of the last call, for when the learner starts again. */
    clearError: mutation.reset,
  };
}
