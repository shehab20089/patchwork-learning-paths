import { useMutation, useQueryClient } from "@tanstack/react-query";

import { pathApi } from "../api/pathApi";
import { pathKeys } from "../api/queryKeys";

/** Moves a module to "in progress". */
export function useStartModule() {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: pathApi.startModule,
    onSuccess: (module) => {
      queryClient.setQueryData(pathKeys.module(module.skill.id), module);
      return queryClient.invalidateQueries({ queryKey: pathKeys.view() });
    },
  });

  return { startModule: mutation.mutate, isPending: mutation.isPending };
}
