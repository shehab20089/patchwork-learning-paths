import { USER_URL } from "@/constants/user";
import axiosInstance from "@/lib/axios";

import type { Explanation, Resources, Suggestion } from "./types";

// Finding resources takes two steps on the server, a web search and a pick,
// and each may take the coach's whole time limit. So this call waits longer
// than the others.
const FIND_RESOURCES_TIMEOUT_MS = 60_000;

// The coach always answers: with the AI model, or by rules when the model
// fails. "source" says which one it was. To retry, send the same call again.
export const coachApi = {
  explainModule: async (skillId: number) => {
    const { data } = await axiosInstance.post<Explanation>(
      `${USER_URL}/path/modules/${skillId}/explain`,
    );
    return data;
  },

  /**
   * Asks for pages on the web to learn a module from. `leaveOut` lists the
   * addresses of links the learner already got, so the answer holds other
   * ones. Its list of resources is empty when the search found nothing new.
   */
  findResources: async (skillId: number, leaveOut: string[] = []) => {
    const { data } = await axiosInstance.post<Resources>(
      `${USER_URL}/path/modules/${skillId}/resources`,
      leaveOut.length > 0 ? { exclude: leaveOut } : undefined,
      { timeout: FIND_RESOURCES_TIMEOUT_MS },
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
