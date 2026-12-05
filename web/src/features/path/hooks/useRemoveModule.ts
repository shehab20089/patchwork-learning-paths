import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";

import { pathApi } from "../api/pathApi";
import { pathKeys } from "../api/queryKeys";

/** Takes a module out of the path. Go keeps its ticks in case it comes back. */
export function useRemoveModule() {
  const { t } = useTranslation();
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: pathApi.removeModule,
    meta: { successMessage: t("path.removedNotice") },
    onSuccess: (path, skillId) => {
      queryClient.setQueryData(pathKeys.view(), path);
      queryClient.removeQueries({ queryKey: pathKeys.module(skillId) });
      // Another module may have waited for this one: its details are old now.
      return queryClient.invalidateQueries({ queryKey: pathKeys.modules() });
    },
  });

  return { removeModule: mutation.mutate, isPending: mutation.isPending };
}
