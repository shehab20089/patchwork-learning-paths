import { createBrowserRouter } from "react-router";

import { gapRoutes } from "@/features/gap";
import { pathRoutes } from "@/features/path";
import { profileRoutes } from "@/features/profile";
import { MainLayout } from "@/layouts/MainLayout";

import { ErrorPage } from "./ErrorPage";
import { RequireNoPath, RequirePath } from "./guards";
import { NotFoundPage } from "./NotFoundPage";

export const router = createBrowserRouter([
  {
    element: <MainLayout />,
    errorElement: <ErrorPage />,
    children: [
      { element: <RequirePath />, children: [...pathRoutes, ...profileRoutes] },
      { element: <RequireNoPath />, children: [...gapRoutes] },
    ],
  },
  { path: "*", element: <NotFoundPage /> },
]);
