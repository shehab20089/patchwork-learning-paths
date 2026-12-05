import { useMutation, useQueryClient } from "@tanstack/react-query";

import { pathApi } from "../api/pathApi";
import { pathKeys } from "../api/queryKeys";
import { usePathStore } from "../stores/usePathStore";

/**
 * Marks a module done. The outcome is Go's answer: what opened up and what
 * comes next.
 */
export function useFinishModule(skillId: number) {
  const queryClient = useQueryClient();
  const markUnlocked = usePathStore((s) => s.markUnlocked);
  const mutation = useMutation({
    mutationFn: () => pathApi.finishModule(skillId),
    onSuccess: (outcome) => {
      markUnlocked(outcome.unlocked.map((module) => module.skill.id));
      return queryClient.invalidateQueries({ queryKey: pathKeys.all });
    },
  });

  return {
    finishModule: () => mutation.mutate(),
    outcome: mutation.data,
    isPending: mutation.isPending,
  };
}
