import { Navigate, Outlet } from "react-router";

import { ErrorState } from "@/components/ErrorState";
import { PageLoader } from "@/components/PageLoader";
import { usePath } from "@/features/path";
import { ROUTER_CONSTANTS } from "@/constants/routerConstants";

// Which pages a learner can open depends on one thing: whether they have a
// path. Without one, every page leads to setup. With one, setup is over.

type GuardProps = {
  /** Whether the pages under this guard are for learners who have a path. */
  needsPath: boolean;
};

function PathGuard({ needsPath }: GuardProps) {
  const { hasPath, isLoading, error, refetch } = usePath();

  if (isLoading) return <PageLoader />;
  if (error) {
    return (
      <main className="mx-auto max-w-[1264px] p-6">
        <ErrorState error={error} onRetry={() => void refetch()} />
      </main>
    );
  }
  if (hasPath !== needsPath) {
    const to = hasPath ? ROUTER_CONSTANTS.PATH.HOME : ROUTER_CONSTANTS.SETUP.HOME;
    return <Navigate to={to} replace />;
  }
  return <Outlet />;
}

/** Pages for a learner who has a path. Others are sent to setup. */
export function RequirePath() {
  return <PathGuard needsPath />;
}

/** Setup: for a learner who has no path yet. Others are sent to their path. */
export function RequireNoPath() {
  return <PathGuard needsPath={false} />;
}
