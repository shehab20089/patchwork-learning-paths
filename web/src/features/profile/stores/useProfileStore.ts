import { create } from "zustand";

/** Which list a picked skill goes to: the skills the learner has, or the skills of the goal. */
export type SkillPicker = "known" | "goal";

type ProfileState = {
  /** The skill picker that is open, if any. */
  picker: SkillPicker | null;
  openPicker: (picker: SkillPicker) => void;
  closePicker: () => void;
};

/** What the profile editor shows. The profile itself lives in the form. */
export const useProfileStore = create<ProfileState>()((set) => ({
  picker: null,
  openPicker: (picker) => set({ picker }),
  closePicker: () => set({ picker: null }),
}));
