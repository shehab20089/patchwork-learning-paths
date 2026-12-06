import { USER_URL } from "@/constants/user";
import axiosInstance from "@/lib/axios";

import { toDownloadName } from "../utils/downloadName";
import type { AddSource, ModuleDetail, Outcome, Path } from "./types";

const PATH_URL = `${USER_URL}/path`;
const moduleUrl = (skillId: number) => `${PATH_URL}/modules/${skillId}`;

export const pathApi = {
  get: async () => {
    const { data } = await axiosInstance.get<Path>(PATH_URL);
    return data;
  },

  /** Makes the path hold exactly these skills. Progress on a skill that stays is kept. */
  piece: async (skillIds: number[]) => {
    const { data } = await axiosInstance.put<Path>(PATH_URL, { skillIds });
    return data;
  },

  /** Says how many hours a week the learner studies. 0 takes the pace away. */
  setPace: async (hoursPerWeek: number) => {
    const { data } = await axiosInstance.put<Path>(`${PATH_URL}/pace`, { hoursPerWeek });
    return data;
  },

  addModule: async ({ skillId, source }: { skillId: number; source: AddSource }) => {
    const { data } = await axiosInstance.post<Path>(`${PATH_URL}/modules`, { skillId, source });
    return data;
  },

  removeModule: async (skillId: number) => {
    const { data } = await axiosInstance.delete<Path>(moduleUrl(skillId));
    return data;
  },

  getModule: async (skillId: number) => {
    const { data } = await axiosInstance.get<ModuleDetail>(moduleUrl(skillId));
    return data;
  },

  startModule: async (skillId: number) => {
    const { data } = await axiosInstance.post<ModuleDetail>(`${moduleUrl(skillId)}/start`);
    return data;
  },

  setCheck: async ({
    skillId,
    number,
    ticked,
  }: {
    skillId: number;
    number: number;
    ticked: boolean;
  }) => {
    const { data } = await axiosInstance.put<ModuleDetail>(
      `${moduleUrl(skillId)}/checks/${number}`,
      { ticked },
    );
    return data;
  },

  /** Puts a link on a check, or replaces the one that is there. Go answers with the module. */
  setLink: async ({ skillId, number, url }: { skillId: number; number: number; url: string }) => {
    const { data } = await axiosInstance.put<ModuleDetail>(
      `${moduleUrl(skillId)}/checks/${number}/link`,
      { url },
    );
    return data;
  },

  removeLink: async ({ skillId, number }: { skillId: number; number: number }) => {
    const { data } = await axiosInstance.delete<ModuleDetail>(
      `${moduleUrl(skillId)}/checks/${number}/link`,
    );
    return data;
  },

  /**
   * The whole path as a text file, written by Go: the goal, the progress and
   * every check. The name of the file comes with it.
   */
  exportPath: async () => {
    const response = await axiosInstance.get<Blob>(`${PATH_URL}/export`, {
      responseType: "blob",
    });
    return {
      blob: response.data,
      name: toDownloadName(response.headers["content-disposition"]),
    };
  },

  /** Marks a module done. Go answers with what opened up and what comes next. */
  finishModule: async (skillId: number) => {
    const { data } = await axiosInstance.post<Outcome>(`${moduleUrl(skillId)}/done`);
    return data;
  },
};
