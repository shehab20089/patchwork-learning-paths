import { useMutation, useQueryClient } from "@tanstack/react-query";

import { pathApi } from "../api/pathApi";
import { pathKeys } from "../api/queryKeys";

/** Ticks or unticks one check of a module. Go moves the status along with it. */
export function useSetCheck(skillId: number) {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: (check: { number: number; ticked: boolean }) =>
      pathApi.setCheck({ skillId, ...check }),
    onSuccess: (module) => {
      queryClient.setQueryData(pathKeys.module(skillId), module);
      return queryClient.invalidateQueries({ queryKey: pathKeys.view() });
    },
  });

  return {
    setCheck: (number: number, ticked: boolean) => mutation.mutate({ number, ticked }),
    isPending: mutation.isPending,
  };
}
