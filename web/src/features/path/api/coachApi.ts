import { USER_URL } from "@/constants/user";
import axiosInstance from "@/lib/axios";

import type { Explanation, Suggestion } from "./types";

// The coach always answers: with the AI model, or by rules when the model
// fails. "source" says which one it was. To retry, send the same call again.
export const coachApi = {
  explainModule: async (skillId: number) => {
    const { data } = await axiosInstance.post<Explanation>(
      `${USER_URL}/path/modules/${skillId}/explain`,
    );
    return data;
  },

  /** Asks for one skill to add. `exclude` lists skills the learner already said no to. */
  suggest: async (exclude: number[]) => {
    const { data } = await axiosInstance.post<Suggestion>(`${USER_URL}/coach/suggestion`, {
      exclude,
    });
    return data;
  },
};
