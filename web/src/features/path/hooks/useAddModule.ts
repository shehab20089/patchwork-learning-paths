import { useMutation, useQueryClient } from "@tanstack/react-query";

import { pathApi } from "../api/pathApi";
import { pathKeys } from "../api/queryKeys";

/** Adds a skill to the path: picked by the learner, or suggested by the coach. */
export function useAddModule() {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: pathApi.addModule,
    onSuccess: (path) => {
      queryClient.setQueryData(pathKeys.view(), path);
      // A module of the path may now wait for the new one: its details are old.
      return queryClient.invalidateQueries({ queryKey: pathKeys.modules() });
    },
  });

  return { addModule: mutation.mutate, isPending: mutation.isPending };
}
