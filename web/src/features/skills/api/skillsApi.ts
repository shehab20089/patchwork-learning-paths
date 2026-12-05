import axiosInstance from "@/lib/axios";

import type { SkillsResponse } from "./types";

export const skillsApi = {
  /** Searches the skill graph by name. An empty search lists every skill. */
  search: async (search: string) => {
    const { data } = await axiosInstance.get<SkillsResponse>("/skills", {
      params: search ? { q: search } : undefined,
    });
    return data.skills;
  },
};
