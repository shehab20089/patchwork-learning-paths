import { create } from "zustand";

import { resetOnStartOver } from "@/stores/learnerStores";

import type { ModuleState } from "../utils/moduleState";

type PathState = {
  /** The module that is open in the dialog, if any. */
  openModuleId: number | null;
  /** The status the legend highlights, if any. */
  filter: ModuleState | null;
  /** Whether the dialog to add a skill to the path is open. */
  isAddingSkill: boolean;
  /** Modules that became ready when the last module was finished. They get a "Now ready" tag. */
  unlockedIds: number[];
  /** Suggestions of the coach the learner said "not now" to. The coach is asked for another one. */
  declinedIdeaIds: number[];
  /**
   * Per module, the addresses of links the coach showed before the ones on
   * screen now. A search for other links leaves them out.
   */
  shownLinks: Record<number, string[]>;
  /**
   * The learner finished the path a moment ago. The finished path then comes
   * in with an entrance, once.
   */
  justFinished: boolean;

  openModule: (skillId: number) => void;
  closeModule: () => void;
  toggleFilter: (state: ModuleState) => void;
  openAddSkill: () => void;
  closeAddSkill: () => void;
  markUnlocked: (skillIds: number[]) => void;
  declineIdea: (skillId: number) => void;
  rememberLinks: (skillId: number, urls: string[]) => void;
  markPathFinished: () => void;
  endEntrance: () => void;
};

/** What the path page shows. The path itself comes from the Go API. */
export const usePathStore = create<PathState>()((set) => ({
  openModuleId: null,
  filter: null,
  isAddingSkill: false,
  unlockedIds: [],
  declinedIdeaIds: [],
  shownLinks: {},
  justFinished: false,

  // Opening a module means the learner has moved on: no entrance after it.
  openModule: (skillId) => set({ openModuleId: skillId, justFinished: false }),
  closeModule: () => set({ openModuleId: null }),
  toggleFilter: (state) => set((s) => ({ filter: s.filter === state ? null : state })),
  openAddSkill: () => set({ isAddingSkill: true }),
  closeAddSkill: () => set({ isAddingSkill: false }),
  markUnlocked: (skillIds) => set({ unlockedIds: skillIds }),
  declineIdea: (skillId) =>
    set((s) => ({
      declinedIdeaIds: s.declinedIdeaIds.includes(skillId)
        ? s.declinedIdeaIds
        : [...s.declinedIdeaIds, skillId],
    })),
  rememberLinks: (skillId, urls) =>
    set((s) => ({ shownLinks: { ...s.shownLinks, [skillId]: urls } })),
  markPathFinished: () => set({ justFinished: true }),
  endEntrance: () => set({ justFinished: false }),
}));

resetOnStartOver(usePathStore);
