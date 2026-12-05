import { RouterProvider } from "react-router/dom";

import { Toaster } from "@/components/Toaster";
import { useDocumentDirection } from "@/hooks/useDocumentDirection";
import { QueryProvider } from "@/lib/reactQuery/QueryProvider";
import { router } from "@/router";

/** Providers only. The pages live in the features. */
export default function App() {
  useDocumentDirection();

  return (
    <QueryProvider>
      <RouterProvider router={router} />
      <Toaster />
    </QueryProvider>
  );
}
