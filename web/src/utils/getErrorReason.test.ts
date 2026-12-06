import { AxiosError, type AxiosResponse } from "axios";
import { describe, expect, it } from "vitest";

import { getErrorReason } from "./getErrorReason";

function failedCall(status: number, data: unknown): AxiosError {
  const response = { status, data } as AxiosResponse;
  return new AxiosError("Request failed", "ERR_BAD_REQUEST", undefined, undefined, response);
}

describe("getErrorReason", () => {
  it("gives the reason Go answered with", () => {
    const error = failedCall(400, {
      error: { code: "bad_link", message: "The link is too long.", reason: "too_long" },
    });
    expect(getErrorReason(error)).toBe("too_long");
  });

  it("gives nothing for an error without a reason", () => {
    const error = failedCall(400, {
      error: { code: "bad_link", message: "The link has a space." },
    });
    expect(getErrorReason(error)).toBeUndefined();
    expect(getErrorReason(failedCall(502, "Bad gateway"))).toBeUndefined();
  });

  it("gives nothing when there was no answer, or no call", () => {
    expect(getErrorReason(new AxiosError("Network Error", "ERR_NETWORK"))).toBeUndefined();
    expect(getErrorReason(new Error("boom"))).toBeUndefined();
    expect(getErrorReason(undefined)).toBeUndefined();
  });
});
