import { create } from "zustand";

import { resetOnStartOver } from "@/stores/learnerStores";

/** Which list a picked skill goes to: the skills the learner has, or the skills of the goal. */
export type SkillPicker = "known" | "goal";

type ProfileState = {
  /** The skill picker that is open, if any. */
  picker: SkillPicker | null;
  /** Whether the dialog that asks "start over?" is open. */
  isAskingStartOver: boolean;

  openPicker: (picker: SkillPicker) => void;
  closePicker: () => void;
  askStartOver: () => void;
  closeStartOver: () => void;
};

/** What the profile editor shows. The profile itself lives in the form. */
export const useProfileStore = create<ProfileState>()((set) => ({
  picker: null,
  isAskingStartOver: false,

  openPicker: (picker) => set({ picker }),
  closePicker: () => set({ picker: null }),
  askStartOver: () => set({ isAskingStartOver: true }),
  closeStartOver: () => set({ isAskingStartOver: false }),
}));

resetOnStartOver(useProfileStore);
