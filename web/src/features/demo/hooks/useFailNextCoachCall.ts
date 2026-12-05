import { useMutation } from "@tanstack/react-query";
import { useTranslation } from "react-i18next";

import { demoApi } from "../api/demoApi";

/** Makes the next call to the AI model fail, so the fallback can be shown. */
export function useFailNextCoachCall() {
  const { t } = useTranslation();
  const mutation = useMutation({
    mutationFn: demoApi.failNextCoachCall,
    meta: { successMessage: t("demo.failNextArmed") },
  });

  return { failNextCoachCall: () => mutation.mutate(), isPending: mutation.isPending };
}
