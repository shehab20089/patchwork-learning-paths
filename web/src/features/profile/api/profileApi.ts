import { USER_URL } from "@/constants/user";
import axiosInstance from "@/lib/axios";

import type {
  CompareGoalsResponse,
  GoalTemplatesResponse,
  PreviewProfileResponse,
  Profile,
  ProfileBody,
  SaveProfileResponse,
  SkillsFromText,
  SkillsFromTextBody,
} from "./types";

export const profileApi = {
  get: async () => {
    const { data } = await axiosInstance.get<Profile>(`${USER_URL}/profile`);
    return data;
  },

  /** Saves the profile. If the learner has a path, Go pieces it again and says what changed. */
  save: async (body: ProfileBody) => {
    const { data } = await axiosInstance.put<SaveProfileResponse>(`${USER_URL}/profile`, body);
    return data;
  },

  /** Asks what saving the profile would do to the path. Saves nothing. */
  preview: async (body: ProfileBody) => {
    const { data } = await axiosInstance.post<PreviewProfileResponse>(
      `${USER_URL}/profile/preview`,
      body,
    );
    return data.change;
  },

  /** Makes Go forget the profile, the path and the progress of the learner. */
  startOver: async () => {
    await axiosInstance.delete(USER_URL);
  },

  /**
   * Asks the coach which skills a text shows. This is the call that sends the
   * text to the AI model. It saves nothing.
   */
  findSkillsInText: async (body: SkillsFromTextBody) => {
    const { data } = await axiosInstance.post<SkillsFromText>(
      `${USER_URL}/coach/skills-from-text`,
      body,
    );
    return data;
  },

  getGoalTemplates: async () => {
    const { data } = await axiosInstance.get<GoalTemplatesResponse>("/goal-templates");
    return data.goalTemplates;
  },

  /** Asks how far each ready-made goal is for a learner with these skills. Saves nothing. */
  compareGoals: async (skillIds: number[]) => {
    const { data } = await axiosInstance.post<CompareGoalsResponse>("/goal-templates/compare", {
      skillIds,
    });
    return data.goals;
  },
};
