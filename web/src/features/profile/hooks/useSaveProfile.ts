import { useMutation, useQueryClient } from "@tanstack/react-query";

import { learnerKeys } from "@/lib/reactQuery/learnerKeys";

import { profileApi } from "../api/profileApi";
import { profileKeys } from "../api/queryKeys";

/** Saves the profile. Go pieces the path again, so everything about the learner is loaded anew. */
export function useSaveProfile() {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: profileApi.save,
    onSuccess: async (result) => {
      queryClient.setQueryData(profileKeys.detail(), result.profile);
      // What the coach said was based on the old profile.
      queryClient.removeQueries({ queryKey: learnerKeys.coach() });
      await queryClient.invalidateQueries({ queryKey: learnerKeys.all });
    },
  });

  return { saveProfile: mutation.mutateAsync, isPending: mutation.isPending };
}
