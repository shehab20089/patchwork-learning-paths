import { useMutation, useQueryClient } from "@tanstack/react-query";

import { pathApi } from "../api/pathApi";
import { pathKeys } from "../api/queryKeys";

/** Asks Go to piece the path from the skills the learner chose to learn. */
export function usePiecePath() {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: pathApi.piece,
    onSuccess: (path) => {
      queryClient.setQueryData(pathKeys.view(), path);
      return queryClient.invalidateQueries({ queryKey: pathKeys.modules() });
    },
  });

  return { piecePath: mutation.mutate, isPending: mutation.isPending };
}
