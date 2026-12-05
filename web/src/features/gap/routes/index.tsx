import type { RouteObject } from "react-router";

import { ROUTER_CONSTANTS } from "@/constants/routerConstants";
import { lazy } from "@/utils/lazyWithRetry";

const SetupPage = lazy(() => import("./SetupPage"));

export const gapRoutes: RouteObject[] = [
  { path: ROUTER_CONSTANTS.SETUP.HOME, element: <SetupPage /> },
];
