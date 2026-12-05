import { isAxiosError } from "axios";

import type { ApiErrorBody } from "@/types/api";

/** Turns any failure into one sentence a person can read. */
export function getErrorMessage(error: unknown, fallback = "Something went wrong."): string {
  if (isAxiosError<ApiErrorBody>(error)) {
    const message = error.response?.data?.error?.message;
    if (message) return message;
    if (!error.response) return "The server did not answer. Is it running?";
  }
  return error instanceof Error && error.message ? error.message : fallback;
}
