import { AxiosError, type AxiosResponse } from "axios";
import { describe, expect, it } from "vitest";

import { getErrorCode } from "./getErrorCode";

function failedCall(status: number, data: unknown): AxiosError {
  const response = { status, data } as AxiosResponse;
  return new AxiosError("Request failed", "ERR_BAD_REQUEST", undefined, undefined, response);
}

describe("getErrorCode", () => {
  it("gives the code Go answered with", () => {
    const error = failedCall(400, { error: { code: "invalid", message: "Too many hours." } });
    expect(getErrorCode(error)).toBe("invalid");
  });

  it("gives nothing when the answer has no code", () => {
    expect(getErrorCode(failedCall(502, "Bad gateway"))).toBeUndefined();
  });

  it("gives nothing when the server did not answer", () => {
    expect(getErrorCode(new AxiosError("Network Error", "ERR_NETWORK"))).toBeUndefined();
  });

  it("gives nothing for a failure that is not a call", () => {
    expect(getErrorCode(new Error("boom"))).toBeUndefined();
    expect(getErrorCode(undefined)).toBeUndefined();
  });
});
