import { describe, expect, it } from "vitest";
import { create } from "zustand";

import { resetLearnerStores, resetOnStartOver } from "./learnerStores";

type CounterState = { count: number; add: () => void };

const newCounter = () =>
  create<CounterState>()((set) => ({
    count: 0,
    add: () => set((s) => ({ count: s.count + 1 })),
  }));

describe("learnerStores", () => {
  it("puts a signed-up store back to its first state, and keeps its actions", () => {
    const useCounter = newCounter();
    resetOnStartOver(useCounter);
    useCounter.getState().add();
    useCounter.getState().add();

    resetLearnerStores();
    expect(useCounter.getState().count).toBe(0);

    useCounter.getState().add();
    expect(useCounter.getState().count).toBe(1);
  });

  it("leaves a store alone that did not sign up", () => {
    const useCounter = newCounter();
    useCounter.getState().add();

    resetLearnerStores();
    expect(useCounter.getState().count).toBe(1);
  });
});
