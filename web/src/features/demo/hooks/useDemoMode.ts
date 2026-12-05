import { useQuery } from "@tanstack/react-query";

import { demoQueries } from "../api/queryKeys";

/** Whether the server runs for a demo. Only then the demo controls show. */
export function useDemoMode() {
  const query = useQuery({ ...demoQueries.health(), meta: { skipErrorToast: true } });

  return { isDemo: query.data?.demo ?? false };
}
