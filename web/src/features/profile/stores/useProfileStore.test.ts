import { beforeEach, describe, expect, it } from "vitest";

import { resetLearnerStores } from "@/stores/learnerStores";

import { useProfileStore } from "./useProfileStore";

const initial = useProfileStore.getState();

describe("useProfileStore", () => {
  beforeEach(() => useProfileStore.setState(initial, true));

  it("starts with no picker open", () => {
    expect(useProfileStore.getState().picker).toBeNull();
  });

  it("opens one picker at a time and closes it", () => {
    useProfileStore.getState().openPicker("known");
    useProfileStore.getState().openPicker("goal");
    expect(useProfileStore.getState().picker).toBe("goal");

    useProfileStore.getState().closePicker();
    expect(useProfileStore.getState().picker).toBeNull();
  });

  it("asks before starting over, and can take the question back", () => {
    useProfileStore.getState().askStartOver();
    expect(useProfileStore.getState().isAskingStartOver).toBe(true);

    useProfileStore.getState().closeStartOver();
    expect(useProfileStore.getState().isAskingStartOver).toBe(false);
  });

  it("closes what is open when the learner starts over", () => {
    useProfileStore.getState().openPicker("goal");
    useProfileStore.getState().askStartOver();

    resetLearnerStores();
    const { picker, isAskingStartOver } = useProfileStore.getState();
    expect({ picker, isAskingStartOver }).toEqual({ picker: null, isAskingStartOver: false });
  });
});
