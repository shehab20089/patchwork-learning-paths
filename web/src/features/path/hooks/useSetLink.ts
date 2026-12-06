import { useMutation, useQueryClient } from "@tanstack/react-query";

import { pathApi } from "../api/pathApi";
import { pathKeys } from "../api/queryKeys";

/**
 * Puts a link on one check of a module, or replaces the one that is there.
 * Go checks the address and answers with the module.
 */
export function useSetLink(skillId: number) {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: (link: { number: number; url: string }) => pathApi.setLink({ skillId, ...link }),
    onSuccess: (module) => {
      queryClient.setQueryData(pathKeys.module(skillId), module);
      // The path lists every link. It is fetched again, and nobody waits for it.
      void queryClient.invalidateQueries({ queryKey: pathKeys.view() });
    },
    // A failed save is shown next to the field, and the old link stays.
    meta: { skipErrorToast: true },
  });

  return {
    setLink: mutation.mutate,
    isSaving: mutation.isPending,
    /** Why the last save failed. Null when it worked, and while one runs. */
    error: mutation.error,
    /** Forgets the error of the last save, for when the learner starts again. */
    clearError: mutation.reset,
  };
}
