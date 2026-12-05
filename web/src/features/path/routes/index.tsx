import type { RouteObject } from "react-router";

import { ROUTER_CONSTANTS } from "@/constants/routerConstants";
import { lazy } from "@/utils/lazyWithRetry";

const PathPage = lazy(() => import("./PathPage"));

export const pathRoutes: RouteObject[] = [
  { path: ROUTER_CONSTANTS.PATH.HOME, element: <PathPage /> },
];
