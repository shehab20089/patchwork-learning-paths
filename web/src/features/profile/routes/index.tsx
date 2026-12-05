import type { RouteObject } from "react-router";

import { ROUTER_CONSTANTS } from "@/constants/routerConstants";
import { lazy } from "@/utils/lazyWithRetry";

const ProfilePage = lazy(() => import("./ProfilePage"));

export const profileRoutes: RouteObject[] = [
  { path: ROUTER_CONSTANTS.PROFILE.HOME, element: <ProfilePage /> },
];
