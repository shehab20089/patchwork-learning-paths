import { useQuery } from "@tanstack/react-query";

import { pathQueries } from "../api/queryKeys";
import type { Progress } from "../api/types";

const NO_PROGRESS: Progress = { modulesDone: 0, modulesTotal: 0, checksDone: 0, checksTotal: 0 };

/** The learning path of the learner, as Go worked it out. */
export function usePath() {
  const query = useQuery(pathQueries.view());
  const modules = query.data?.modules ?? [];

  return {
    modules,
    progress: query.data?.progress ?? NO_PROGRESS,
    /** Rough hours for the whole path, and for what is still open. Go adds them up. */
    hoursTotal: query.data?.hoursTotal ?? 0,
    hoursLeft: query.data?.hoursLeft ?? 0,
    /** The weeks the rest takes at the learner's hours a week. Null without a pace. */
    pace: query.data?.pace ?? null,
    /** The checks the learner put a link on, in the order of the path. */
    proof: query.data?.proof ?? [],
    /** What Go suggests to do now, best first. */
    next: query.data?.next ?? [],
    hasPath: modules.length > 0,
    /** Every module is done. Go decides this. */
    isDone: query.data?.done ?? false,
    isLoading: query.isLoading,
    error: query.error,
    refetch: query.refetch,
  };
}
