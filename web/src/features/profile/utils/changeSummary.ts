import type { PathModule, Stage } from "@/types/api";

import type { PathChange } from "../api/types";

/** What happens to one module when the profile changes. */
export type ChangeKind = "new" | "out" | "stays";

export type ChangeTile = { module: PathModule; kind: ChangeKind };
export type ChangeRow = { stage: Stage; tiles: ChangeTile[] };

/** A change of the path, arranged for the preview. */
export type ChangeSummary = {
  /** One row per stage, lowest stage first. */
  rows: ChangeRow[];
  added: number;
  removed: number;
  /** Finished modules that stay in the path. */
  finishedStay: number;
  /** Ticks on modules that leave. Go keeps them in case a module comes back. */
  savedChecks: number;
  /** Rough hours still to go on the path after the change. Go works them out. */
  hoursLeft: number;
  hasChanges: boolean;
};

const EMPTY_CHANGE: PathChange = { added: [], removed: [], kept: [], hoursLeft: 0 };

/** Arranges what Go says about a change. It decides nothing itself. */
export function toChangeSummary(change: PathChange = EMPTY_CHANGE): ChangeSummary {
  const tiles: ChangeTile[] = [
    ...change.kept.map((module) => ({ module, kind: "stays" as const })),
    ...change.added.map((module) => ({ module, kind: "new" as const })),
    ...change.removed.map((module) => ({ module, kind: "out" as const })),
  ];

  const byStage = new Map<number, ChangeRow>();
  for (const tile of tiles) {
    const { stage } = tile.module;
    const row = byStage.get(stage.number) ?? { stage, tiles: [] };
    row.tiles.push(tile);
    byStage.set(stage.number, row);
  }

  return {
    rows: [...byStage.values()].sort((a, b) => a.stage.number - b.stage.number),
    added: change.added.length,
    removed: change.removed.length,
    finishedStay: change.kept.filter((module) => module.status === "done").length,
    savedChecks: change.removed.reduce((sum, module) => sum + module.checksDone, 0),
    hoursLeft: change.hoursLeft,
    hasChanges: change.added.length > 0 || change.removed.length > 0,
  };
}
