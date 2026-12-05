import type { PathModule, Stage } from "@/types/api";

/**
 * How a module shows on the quilt. Go decides the facts (status, ready):
 * this only gives each case one name.
 */
export type ModuleState = "done" | "doing" | "ready" | "later";

export const MODULE_STATES = ["done", "doing", "ready", "later"] as const satisfies ModuleState[];

export function stateOf(module: PathModule): ModuleState {
  if (module.status === "done") return "done";
  if (module.status === "in_progress") return "doing";
  return module.ready ? "ready" : "later";
}

export function countByState(modules: PathModule[]): Record<ModuleState, number> {
  const counts: Record<ModuleState, number> = { done: 0, doing: 0, ready: 0, later: 0 };
  for (const module of modules) counts[stateOf(module)]++;
  return counts;
}

export type StageTile = {
  module: PathModule;
  /** The place of the module in the order Go suggests, counted from 1. */
  order: number;
};

export type StageRow = { stage: Stage; tiles: StageTile[] };

/** Splits a path into one row per stage and keeps the order of the modules. */
export function toStageRows(modules: PathModule[]): StageRow[] {
  const rows = new Map<number, StageRow>();
  modules.forEach((module, index) => {
    const row = rows.get(module.stage.number) ?? { stage: module.stage, tiles: [] };
    row.tiles.push({ module, order: index + 1 });
    rows.set(module.stage.number, row);
  });
  return [...rows.values()].sort((a, b) => a.stage.number - b.stage.number);
}

/** The share of all checks that are ticked, from 0 to 100. */
export function percentDone(checksDone: number, checksTotal: number): number {
  if (checksTotal <= 0) return 0;
  return Math.round((checksDone / checksTotal) * 100);
}
