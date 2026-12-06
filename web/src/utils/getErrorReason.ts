import { isAxiosError } from "axios";

import type { ApiErrorBody } from "@/types/api";

/**
 * The second word Go gave a failed call, like "too_long" next to the code
 * "bad_link". Undefined for the many errors that have none.
 */
export function getErrorReason(error: unknown): string | undefined {
  if (!isAxiosError<ApiErrorBody>(error)) return undefined;
  return error.response?.data?.error?.reason;
}
