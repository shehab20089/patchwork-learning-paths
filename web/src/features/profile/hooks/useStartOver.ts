import { useMutation, useQueryClient } from "@tanstack/react-query";

import { learnerKeys } from "@/lib/reactQuery/learnerKeys";
import { resetLearnerStores } from "@/stores/learnerStores";

import { profileApi } from "../api/profileApi";

/**
 * Starts over: Go forgets the profile, the path and the progress, and the
 * screens forget what they remembered about them.
 */
export function useStartOver() {
  const queryClient = useQueryClient();
  const mutation = useMutation({
    mutationFn: profileApi.startOver,
    onSuccess: async () => {
      resetLearnerStores();
      // Everything about the learner is loaded anew. The path comes back
      // empty, and the route guard then leads to the setup.
      await queryClient.resetQueries({ queryKey: learnerKeys.all });
    },
  });

  return { startOver: () => mutation.mutate(), isPending: mutation.isPending };
}
