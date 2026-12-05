import { beforeEach, describe, expect, it } from "vitest";

import { resetLearnerStores } from "@/stores/learnerStores";

import { usePathStore } from "./usePathStore";

const initial = usePathStore.getState();

describe("usePathStore", () => {
  beforeEach(() => usePathStore.setState(initial, true));

  it("opens and closes a module", () => {
    usePathStore.getState().openModule(76);
    expect(usePathStore.getState().openModuleId).toBe(76);

    usePathStore.getState().closeModule();
    expect(usePathStore.getState().openModuleId).toBeNull();
  });

  it("highlights one status, and none when the same one is pressed again", () => {
    usePathStore.getState().toggleFilter("ready");
    expect(usePathStore.getState().filter).toBe("ready");

    usePathStore.getState().toggleFilter("done");
    expect(usePathStore.getState().filter).toBe("done");

    usePathStore.getState().toggleFilter("done");
    expect(usePathStore.getState().filter).toBeNull();
  });

  it("remembers only the modules the last finished module opened up", () => {
    usePathStore.getState().markUnlocked([10, 4]);
    usePathStore.getState().markUnlocked([27]);
    expect(usePathStore.getState().unlockedIds).toEqual([27]);
  });

  it("lists each declined idea once", () => {
    usePathStore.getState().declineIdea(97);
    usePathStore.getState().declineIdea(97);
    usePathStore.getState().declineIdea(21);
    expect(usePathStore.getState().declinedIdeaIds).toEqual([97, 21]);
  });

  it("plays the entrance of a finished path once", () => {
    usePathStore.getState().markPathFinished();
    expect(usePathStore.getState().justFinished).toBe(true);

    usePathStore.getState().endEntrance();
    expect(usePathStore.getState().justFinished).toBe(false);
  });

  it("plays no entrance once the learner has opened a module", () => {
    usePathStore.getState().markPathFinished();
    usePathStore.getState().openModule(76);
    usePathStore.getState().closeModule();
    expect(usePathStore.getState().justFinished).toBe(false);
  });

  it("forgets everything when the learner starts over", () => {
    usePathStore.getState().toggleFilter("done");
    usePathStore.getState().markUnlocked([10]);
    usePathStore.getState().declineIdea(97);

    resetLearnerStores();
    const { filter, unlockedIds, declinedIdeaIds } = usePathStore.getState();
    expect({ filter, unlockedIds, declinedIdeaIds }).toEqual({
      filter: null,
      unlockedIds: [],
      declinedIdeaIds: [],
    });
  });
});
