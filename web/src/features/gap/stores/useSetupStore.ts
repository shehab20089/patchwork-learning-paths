import { create } from "zustand";

import { resetOnStartOver } from "@/stores/learnerStores";
import type { Skill } from "@/types/api";

/** Step 1: what the learner brings. Step 2: the list of skills to learn. */
export type SetupStep = 1 | 2;

type SetupState = {
  step: SetupStep;
  /** Gap skills the learner took off the list. */
  removedIds: number[];
  /** Skills the learner put on the list by hand. */
  added: Skill[];
  /** Whether the dialog to add a skill is open. */
  isAddingSkill: boolean;

  goToStep: (step: SetupStep) => void;
  removeSkill: (skillId: number) => void;
  addSkill: (skill: Skill) => void;
  restoreSkill: (skillId: number) => void;
  restoreRemoved: () => void;
  openAddSkill: () => void;
  closeAddSkill: () => void;
  reset: () => void;
};

const initialState = {
  step: 1 as SetupStep,
  removedIds: [] as number[],
  added: [] as Skill[],
  isAddingSkill: false,
};

/** The learner's edits during setup. The gap itself comes from the Go API. */
export const useSetupStore = create<SetupState>()((set) => ({
  ...initialState,

  goToStep: (step) => set({ step }),
  // Taking a skill off the list: one the learner added goes away, a gap skill is remembered as removed.
  removeSkill: (skillId) =>
    set((s) =>
      s.added.some((skill) => skill.id === skillId)
        ? { added: s.added.filter((skill) => skill.id !== skillId) }
        : { removedIds: [...s.removedIds.filter((id) => id !== skillId), skillId] },
    ),
  // Picking a gap skill that was removed puts it back. It is not an addition:
  // it would then need two clicks to remove again.
  addSkill: (skill) =>
    set((s) => {
      if (s.removedIds.includes(skill.id)) {
        return { removedIds: s.removedIds.filter((id) => id !== skill.id), isAddingSkill: false };
      }
      const isAdded = s.added.some((other) => other.id === skill.id);
      return { added: isAdded ? s.added : [...s.added, skill], isAddingSkill: false };
    }),
  restoreSkill: (skillId) =>
    set((s) => ({ removedIds: s.removedIds.filter((id) => id !== skillId) })),
  restoreRemoved: () => set({ removedIds: [] }),
  openAddSkill: () => set({ isAddingSkill: true }),
  closeAddSkill: () => set({ isAddingSkill: false }),
  reset: () => set(initialState),
}));

resetOnStartOver(useSetupStore);
