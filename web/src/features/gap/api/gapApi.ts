import type { ProfileBody } from "@/features/profile";
import { USER_URL } from "@/constants/user";
import axiosInstance from "@/lib/axios";

import type { Gap } from "./types";

export const gapApi = {
  /**
   * The gap of the saved profile. `skip` lists the missing skills the learner
   * left out: Go then also says how long the list takes without them.
   */
  getSaved: async (skip: number[]) => {
    const { data } = await axiosInstance.get<Gap>(`${USER_URL}/gap`, {
      params: skip.length > 0 ? { skip: skip.join(",") } : undefined,
    });
    return data;
  },

  /** The gap of a profile that is not saved, to show it while the learner is editing. */
  getDraft: async (body: ProfileBody) => {
    const { data } = await axiosInstance.post<Gap>(`${USER_URL}/gap`, body);
    return data;
  },
};
