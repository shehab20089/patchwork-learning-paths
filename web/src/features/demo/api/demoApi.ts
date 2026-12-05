import axiosInstance from "@/lib/axios";

export type Health = {
  status: string;
  /** True when the server was started with -demo. */
  demo: boolean;
};

export const demoApi = {
  getHealth: async () => {
    const { data } = await axiosInstance.get<Health>("/health");
    return data;
  },

  /** Makes the next call to the AI model fail, to show what the screens do then. */
  failNextCoachCall: async () => {
    await axiosInstance.post("/debug/coach/fail-next");
  },
};
