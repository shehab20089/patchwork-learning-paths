import { isAxiosError } from "axios";

import type { ApiErrorBody } from "@/types/api";

/** The code Go gave a failed call, like "invalid". Undefined when Go did not answer. */
export function getErrorCode(error: unknown): string | undefined {
  if (!isAxiosError<ApiErrorBody>(error)) return undefined;
  return error.response?.data?.error?.code;
}
