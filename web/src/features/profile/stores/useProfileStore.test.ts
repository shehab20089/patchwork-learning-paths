import { beforeEach, describe, expect, it } from "vitest";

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
});
