import { beforeEach, describe, expect, it } from "vitest";

import { resetLearnerStores } from "@/stores/learnerStores";

import { useSetupStore } from "./useSetupStore";

const initial = useSetupStore.getState();
const docker = { id: 10, name: "Docker" };

describe("useSetupStore", () => {
  beforeEach(() => useSetupStore.setState(initial, true));

  it("starts at step 1 with no edits", () => {
    const { step, removedIds, added } = useSetupStore.getState();
    expect({ step, removedIds, added }).toEqual({ step: 1, removedIds: [], added: [] });
  });

  it("remembers a gap skill the learner removed, once", () => {
    useSetupStore.getState().removeSkill(4);
    useSetupStore.getState().removeSkill(4);
    expect(useSetupStore.getState().removedIds).toEqual([4]);
  });

  it("adds a skill by hand once and closes the dialog", () => {
    useSetupStore.getState().openAddSkill();
    useSetupStore.getState().addSkill(docker);
    useSetupStore.getState().addSkill(docker);

    expect(useSetupStore.getState().added).toEqual([docker]);
    expect(useSetupStore.getState().isAddingSkill).toBe(false);
  });

  it("drops a skill the learner added when it is removed again", () => {
    useSetupStore.getState().addSkill(docker);
    useSetupStore.getState().removeSkill(docker.id);

    expect(useSetupStore.getState().added).toEqual([]);
    expect(useSetupStore.getState().removedIds).toEqual([]);
  });

  it("puts a removed gap skill back when the learner picks it", () => {
    useSetupStore.getState().openAddSkill();
    useSetupStore.getState().removeSkill(4);
    useSetupStore.getState().addSkill({ id: 4, name: "Skill 4" });

    const { removedIds, added, isAddingSkill } = useSetupStore.getState();
    // It is a gap skill again, not one the learner added by hand.
    expect({ removedIds, added, isAddingSkill }).toEqual({
      removedIds: [],
      added: [],
      isAddingSkill: false,
    });
  });

  it("removes a gap skill that came back with one click", () => {
    useSetupStore.getState().removeSkill(4);
    useSetupStore.getState().addSkill({ id: 4, name: "Skill 4" });
    useSetupStore.getState().removeSkill(4);
    expect(useSetupStore.getState().removedIds).toEqual([4]);
  });

  it("brings back one removed skill and leaves the others out", () => {
    useSetupStore.getState().removeSkill(4);
    useSetupStore.getState().removeSkill(2);
    useSetupStore.getState().restoreSkill(4);
    expect(useSetupStore.getState().removedIds).toEqual([2]);
  });

  it("brings back everything that was removed", () => {
    useSetupStore.getState().removeSkill(4);
    useSetupStore.getState().removeSkill(2);
    useSetupStore.getState().restoreRemoved();
    expect(useSetupStore.getState().removedIds).toEqual([]);
  });

  it("goes back to the start on reset", () => {
    useSetupStore.getState().goToStep(2);
    useSetupStore.getState().removeSkill(4);
    useSetupStore.getState().reset();

    const { step, removedIds } = useSetupStore.getState();
    expect({ step, removedIds }).toEqual({ step: 1, removedIds: [] });
  });

  it("goes back to the start when the learner starts over", () => {
    useSetupStore.getState().goToStep(2);
    useSetupStore.getState().addSkill(docker);

    resetLearnerStores();
    const { step, added } = useSetupStore.getState();
    expect({ step, added }).toEqual({ step: 1, added: [] });
  });
});
